package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidTicketDelete = errors.New("invalid ticket delete")

type DeleteAdminTicketInput struct {
	ActorID   int64  `json:"actor_id"`
	ActorName string `json:"actor_name"`
	ActorType string `json:"actor_type"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

type DeletedTicketAttachment struct {
	Disk string `json:"disk"`
	Path string `json:"path"`
}

type AdminTicketDeleteResult struct {
	TicketNumber string                    `json:"ticket_number"`
	Attachments  []DeletedTicketAttachment `json:"attachments"`
}

func ValidateAdminTicketDelete(ticketID int64, input DeleteAdminTicketInput) map[string]string {
	errs := make(map[string]string)
	if ticketID < 1 {
		errs["ticket_id"] = "Tiket tidak valid."
	}
	if input.ActorID < 1 {
		errs["actor_id"] = "Pengguna yang menghapus tiket tidak valid."
	}
	if name := strings.TrimSpace(input.ActorName); name == "" || utf8.RuneCountInString(name) > 100 {
		errs["actor_name"] = "Nama pengguna wajib diisi dan maksimal 100 karakter."
	}
	if input.ActorType != "Superadmin" {
		errs["actor_type"] = "Hanya Superadmin yang dapat menghapus tiket."
	}
	if len(input.IPAddress) > 45 {
		errs["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		errs["user_agent"] = "Informasi browser terlalu panjang."
	}
	return errs
}

func (r *TicketRepository) DeleteAdminTicket(ctx context.Context, ticketID int64, input DeleteAdminTicketInput) (AdminTicketDeleteResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("ticket database is not configured")
	}
	input.ActorName = strings.TrimSpace(input.ActorName)
	if validationErrors := ValidateAdminTicketDelete(ticketID, input); len(validationErrors) > 0 {
		return AdminTicketDeleteResult{}, fmt.Errorf("%w: %v", ErrInvalidTicketDelete, validationErrors)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("begin admin ticket deletion: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var ticketNumber, title string
	err = tx.QueryRowContext(ctx, `
		SELECT ticket_number, title
		FROM tickets
		WHERE id = ?
		FOR UPDATE`, ticketID).Scan(&ticketNumber, &title)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketDeleteResult{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("load admin ticket for deletion: %w", err)
	}

	attachments, err := loadTicketAttachmentsForDeletion(ctx, tx, ticketID)
	if err != nil {
		return AdminTicketDeleteResult{}, err
	}

	notificationPattern := fmt.Sprintf(`%%"ticket_id":%d,%%`, ticketID)
	terminalNotificationPattern := fmt.Sprintf(`%%"ticket_id":%d}%%`, ticketID)
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM notifications
		WHERE data LIKE ? OR data LIKE ?`,
		notificationPattern, terminalNotificationPattern,
	); err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("delete ticket notifications: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM ticket_histories WHERE ticket_id = ?`, ticketID); err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("delete ticket history: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM ticket_attachments WHERE ticket_id = ?`, ticketID); err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("delete ticket attachments: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tickets WHERE id = ?`, ticketID); err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("delete ticket record: %w", err)
	}

	now := time.Now()
	if err := insertTicketActivityLog(
		ctx, tx, &input.ActorID, "ticket_deleted", ticketID,
		fmt.Sprintf("Tiket %s dihapus oleh %s", ticketNumber, input.ActorName),
		map[string]any{
			"ticket_number": ticketNumber,
			"title":         title,
		},
		nil, input.IPAddress, input.UserAgent, now,
	); err != nil {
		return AdminTicketDeleteResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return AdminTicketDeleteResult{}, fmt.Errorf("commit admin ticket deletion: %w", err)
	}
	return AdminTicketDeleteResult{
		TicketNumber: ticketNumber,
		Attachments:  attachments,
	}, nil
}

func loadTicketAttachmentsForDeletion(ctx context.Context, tx *sql.Tx, ticketID int64) ([]DeletedTicketAttachment, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT disk, path
		FROM ticket_attachments
		WHERE ticket_id = ?
		ORDER BY id
		FOR UPDATE`, ticketID)
	if err != nil {
		return nil, fmt.Errorf("load ticket attachments for deletion: %w", err)
	}
	defer rows.Close()

	attachments := make([]DeletedTicketAttachment, 0)
	for rows.Next() {
		var attachment DeletedTicketAttachment
		if err := rows.Scan(&attachment.Disk, &attachment.Path); err != nil {
			return nil, fmt.Errorf("scan ticket attachment for deletion: %w", err)
		}
		attachments = append(attachments, attachment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read ticket attachments for deletion: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close ticket attachments for deletion: %w", err)
	}
	return attachments, nil
}
