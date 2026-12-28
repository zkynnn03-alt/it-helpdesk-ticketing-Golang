package repository

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidTicketResolution = errors.New("invalid ticket resolution")

type ResolutionProof struct {
	Disk         string `json:"disk"`
	Path         string `json:"path"`
	OriginalName string `json:"original_name"`
	MIMEType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	Checksum     string `json:"checksum"`
}

type ResolveAdminTicketInput struct {
	ActorID         int64            `json:"actor_id"`
	ActorName       string           `json:"actor_name"`
	ActorType       string           `json:"actor_type"`
	IPAddress       string           `json:"ip_address"`
	UserAgent       string           `json:"user_agent"`
	ResolutionNotes *string          `json:"resolution_notes"`
	Note            string           `json:"note"`
	LockMinutes     int              `json:"lock_minutes"`
	Proof           *ResolutionProof `json:"proof"`
}

func ValidateAdminTicketResolution(ticketID int64, input ResolveAdminTicketInput) map[string]string {
	errs := make(map[string]string)
	actorName := strings.TrimSpace(input.ActorName)

	if ticketID < 1 {
		errs["ticket_id"] = "Tiket tidak valid."
	}
	if input.ActorID < 1 {
		errs["actor_id"] = "Pengguna yang menyelesaikan tiket tidak valid."
	}
	if actorName == "" || utf8.RuneCountInString(actorName) > 100 {
		errs["actor_name"] = "Nama pengguna wajib diisi dan maksimal 100 karakter."
	}
	if input.ActorType != "Superadmin" && input.ActorType != "IT Staff" {
		errs["actor_type"] = "Peran pengguna tidak valid."
	}
	if input.LockMinutes < 1 || input.LockMinutes > 240 {
		errs["lock_minutes"] = "Durasi lock tiket tidak valid."
	}
	if input.ResolutionNotes != nil && utf8.RuneCountInString(*input.ResolutionNotes) > 5000 {
		errs["resolution_notes"] = "Solusi maksimal 5000 karakter."
	}
	if utf8.RuneCountInString(input.Note) > 2000 {
		errs["note"] = "Catatan maksimal 2000 karakter."
	}
	if len(input.IPAddress) > 45 {
		errs["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		errs["user_agent"] = "Informasi browser terlalu panjang."
	}
	if input.Proof != nil {
		proof := input.Proof
		prefix := fmt.Sprintf("ticket-proofs/%d/", ticketID)
		filename := strings.TrimPrefix(proof.Path, prefix)
		extension := ""
		for _, candidate := range []string{".jpg", ".png", ".webp"} {
			if strings.HasSuffix(filename, candidate) {
				extension = candidate
				break
			}
		}
		uuid := strings.TrimSuffix(filename, extension)
		uuid = strings.ReplaceAll(uuid, "-", "")
		_, uuidErr := hex.DecodeString(uuid)
		validUUIDFilename := extension != "" && len(uuid) == 32 && uuidErr == nil
		validMIMEType := (proof.MIMEType == "image/jpeg" && extension == ".jpg") ||
			(proof.MIMEType == "image/png" && extension == ".png") ||
			(proof.MIMEType == "image/webp" && extension == ".webp")

		if proof.Disk == "" || utf8.RuneCountInString(proof.Disk) > 30 {
			errs["proof_photo"] = "Disk bukti foto tidak valid."
		}
		if utf8.RuneCountInString(proof.Path) > 255 || !strings.HasPrefix(proof.Path, prefix) ||
			filename == "" || filename == "." || filename == ".." ||
			strings.ContainsAny(filename, `/\`) || strings.Contains(proof.Path, `\`) {
			errs["proof_photo"] = "Lokasi bukti foto tidak valid."
		} else if !validUUIDFilename {
			errs["proof_photo"] = "Format bukti foto harus JPG, JPEG, PNG, atau WebP."
		}
		if proof.OriginalName == "" || utf8.RuneCountInString(proof.OriginalName) > 255 {
			errs["proof_photo"] = "Nama bukti foto tidak valid."
		}
		if !validMIMEType || utf8.RuneCountInString(proof.MIMEType) > 100 {
			errs["proof_photo"] = "Format bukti foto tidak valid."
		}
		if proof.SizeBytes < 1 {
			errs["proof_photo"] = "Ukuran bukti foto tidak valid."
		}
		if proof.Checksum != "" {
			if len(proof.Checksum) != 64 {
				errs["proof_photo"] = "Checksum bukti foto tidak valid."
			} else if _, err := hex.DecodeString(proof.Checksum); err != nil {
				errs["proof_photo"] = "Checksum bukti foto tidak valid."
			}
		}
	}

	return errs
}

func (r *TicketRepository) ResolveAdminTicket(ctx context.Context, ticketID int64, input ResolveAdminTicketInput) (AdminTicketUpdateResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("ticket database is not configured")
	}
	input.ActorName = strings.TrimSpace(input.ActorName)
	if validationErrors := ValidateAdminTicketResolution(ticketID, input); len(validationErrors) > 0 {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: %v", ErrInvalidTicketResolution, validationErrors)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("begin admin ticket resolution: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var (
		ticketNumber           string
		ticketTitle            string
		currentStatusID        int64
		currentStatusName      string
		currentSystemKey       sql.NullString
		currentPICID           sql.NullInt64
		currentPICName         sql.NullString
		currentResolutionNotes sql.NullString
		currentResolvedAt      sql.NullTime
		currentLockedAt        sql.NullTime
		currentLockExpiresAt   sql.NullTime
		currentUpdatedBy       sql.NullString
		currentUpdatedAt       time.Time
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_number, t.title, s.id, s.name, s.system_key, t.pic_id, u.name,
			t.resolution_notes, t.resolved_at, t.locked_at, t.lock_expires_at,
			t.updated_by_name, t.updated_at
		FROM tickets AS t
		JOIN statuses AS s ON s.id = t.status_id
		LEFT JOIN users AS u ON u.id = t.pic_id
		WHERE t.id = ?
		FOR UPDATE`, ticketID).Scan(
		&ticketNumber, &ticketTitle, &currentStatusID, &currentStatusName, &currentSystemKey,
		&currentPICID, &currentPICName, &currentResolutionNotes, &currentResolvedAt,
		&currentLockedAt, &currentLockExpiresAt, &currentUpdatedBy, &currentUpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketUpdateResult{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("load admin ticket for resolution: %w", err)
	}

	now := time.Now()
	currentStatus := ticketStatus{
		ID:        currentStatusID,
		Name:      currentStatusName,
		SystemKey: currentSystemKey,
	}
	isPIC := currentPICID.Valid && currentPICID.Int64 == input.ActorID
	isResolved := isResolvedTicketStatus(currentStatus)
	isLockActive := currentPICID.Valid && currentLockExpiresAt.Valid &&
		currentLockExpiresAt.Time.After(now) && !isResolved

	if isLockActive && !isPIC {
		picName := currentPICName.String
		if picName == "" {
			picName = "petugas lain"
		}
		message := fmt.Sprintf(
			"Tiket sedang ditangani oleh %s hingga %s.",
			picName,
			currentLockExpiresAt.Time.Format("02 Jan 2006, 15:04"),
		)
		if input.ActorType == "Superadmin" {
			message += " Ambil alih tiket terlebih dahulu untuk melanjutkan."
		}
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: %s", ErrAdminTicketDenied, message)
	}
	if input.ActorType != "Superadmin" {
		if isResolved {
			if !isPIC {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: Tiket sudah selesai dan hanya dapat diperbarui oleh PIC atau Superadmin.", ErrAdminTicketDenied)
			}
		} else if currentPICID.Valid && !isPIC {
			return AdminTicketUpdateResult{}, fmt.Errorf("%w: Masa penanganan PIC sebelumnya telah berakhir. Ambil alih tiket terlebih dahulu untuk melanjutkan.", ErrAdminTicketDenied)
		}
	}

	if !isResolvableTicketStatus(currentStatus) {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Tiket ini sudah diselesaikan atau statusnya tidak dapat diselesaikan.", ErrAdminTicketDenied)
	}
	resolvedStatus, err := loadResolveTargetStatus(ctx, tx)
	if err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if resolvedStatus == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Status penyelesaian belum tersedia. Hubungi Superadmin.", ErrAdminTicketDenied)
	}

	var attachmentID any
	if input.Proof != nil {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_attachments (
				ticket_id, uploaded_by_id, purpose, disk, path, original_name,
				mime_type, size_bytes, checksum, created_at, updated_at
			) VALUES (?, ?, 'resolution_proof', ?, ?, ?, ?, ?, ?, ?, ?)`,
			ticketID, input.ActorID, input.Proof.Disk, input.Proof.Path,
			input.Proof.OriginalName, input.Proof.MIMEType, input.Proof.SizeBytes,
			nullableText(input.Proof.Checksum), now, now,
		)
		if err != nil {
			return AdminTicketUpdateResult{}, fmt.Errorf("insert ticket resolution proof: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return AdminTicketUpdateResult{}, fmt.Errorf("get ticket resolution proof ID: %w", err)
		}
		attachmentID = id
	}

	picID := nullIntPointer(currentPICID)
	lockedAt := currentLockedAt
	if picID == nil {
		assignedPICID := input.ActorID
		picID = &assignedPICID
		lockedAt = sql.NullTime{Time: now, Valid: true}
	} else if !lockedAt.Valid {
		lockedAt = sql.NullTime{Time: now, Valid: true}
	}
	lockExpiresAt := now.Add(time.Duration(input.LockMinutes) * time.Minute)

	var resolutionNotes any
	if input.ResolutionNotes != nil {
		resolutionNotes = *input.ResolutionNotes
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets
		SET status_id = ?, resolution_notes = ?, resolved_at = ?,
			updated_by_name = ?, pic_id = ?, locked_at = ?, lock_expires_at = ?,
			updated_at = ?
		WHERE id = ?`,
		resolvedStatus.ID, resolutionNotes, now, input.ActorName, *picID,
		lockedAt.Time, lockExpiresAt, now, ticketID,
	); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("resolve admin ticket: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_histories (
			ticket_id, actor_name, actor_type, action, field_changed,
			old_value, new_value, proof_attachment_id, resolution_notes, created_at
		) VALUES (?, ?, ?, 'ticket_resolved', 'status', ?, ?, ?, ?, ?)`,
		ticketID, input.ActorName, input.ActorType, currentStatusName,
		resolvedStatus.Name, attachmentID, resolutionNotes, now,
	); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("insert ticket resolution history: %w", err)
	}
	if strings.TrimSpace(input.Note) != "" {
		if err := insertTicketHistory(ctx, tx, ticketID, UpdateAdminTicketInput{
			ActorID:   input.ActorID,
			ActorName: input.ActorName,
			ActorType: input.ActorType,
		}, input.ActorType, "note_added", "note", "", input.Note, nil, now); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}

	oldValues := map[string]any{
		"status_id":        currentStatusID,
		"resolution_notes": nullStringValue(currentResolutionNotes),
		"resolved_at":      nullTimeValue(currentResolvedAt),
		"pic_id":           nullIntValue(currentPICID),
		"locked_at":        nullTimeValue(currentLockedAt),
		"lock_expires_at":  nullTimeValue(currentLockExpiresAt),
		"updated_by_name":  nullStringValue(currentUpdatedBy),
		"updated_at":       currentUpdatedAt,
	}
	newValues := map[string]any{
		"status_id":        resolvedStatus.ID,
		"resolution_notes": resolutionNotes,
		"resolved_at":      now,
		"pic_id":           *picID,
		"locked_at":        lockedAt.Time,
		"lock_expires_at":  lockExpiresAt,
		"updated_by_name":  input.ActorName,
		"updated_at":       now,
	}
	if input.Proof != nil {
		newValues["proof_attachment_id"] = attachmentID
	}
	if err := insertTicketActivityLog(
		ctx, tx, &input.ActorID, "ticket_updated", ticketID,
		fmt.Sprintf("Tiket %s diselesaikan oleh %s", ticketNumber, input.ActorName),
		oldValues, newValues, input.IPAddress, input.UserAgent, now,
	); err != nil {
		return AdminTicketUpdateResult{}, err
	}

	notifiableUserIDs, err := ticketNotificationRecipientIDs(ctx, tx)
	if err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("commit admin ticket resolution: %w", err)
	}
	return AdminTicketUpdateResult{
		ID:                ticketID,
		TicketNumber:      ticketNumber,
		Title:             ticketTitle,
		NotifiableUserIDs: notifiableUserIDs,
	}, nil
}

func isResolvableTicketStatus(status ticketStatus) bool {
	if !status.SystemKey.Valid {
		return false
	}
	switch status.SystemKey.String {
	case "open", "in_progress", "waiting":
		return true
	default:
		return false
	}
}

func loadResolveTargetStatus(ctx context.Context, tx *sql.Tx) (*ticketStatus, error) {
	queries := []string{
		`SELECT id, name FROM statuses WHERE system_key = 'resolved' AND is_active = 1 LIMIT 1`,
		`SELECT id, name FROM statuses WHERE system_key IS NULL AND name = 'Resolved' AND is_active = 1 LIMIT 1`,
	}
	for _, query := range queries {
		var status ticketStatus
		err := tx.QueryRowContext(ctx, query).Scan(&status.ID, &status.Name)
		if err == nil {
			return &status, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("load resolution status: %w", err)
		}
	}
	return nil, nil
}
