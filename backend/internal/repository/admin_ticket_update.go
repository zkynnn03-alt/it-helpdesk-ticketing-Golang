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

var (
	ErrAdminTicketNotFound = errors.New("ticket not found")
	ErrAdminTicketDenied   = errors.New("ticket update denied")
	ErrInvalidTicketUpdate = errors.New("invalid ticket update")
)

type UpdateAdminTicketInput struct {
	ActorID              int64   `json:"actor_id"`
	ActorName            string  `json:"actor_name"`
	ActorType            string  `json:"actor_type"`
	IPAddress            string  `json:"ip_address"`
	UserAgent            string  `json:"user_agent"`
	StatusID             int64   `json:"status_id"`
	PriorityID           *int64  `json:"priority_id"`
	DepartmentID         *int64  `json:"department_id"`
	DepartmentIDProvided bool    `json:"department_id_provided"`
	PICID                *int64  `json:"pic_id"`
	ResolutionNotes      *string `json:"resolution_notes"`
	Note                 string  `json:"note"`
	LockMinutes          int     `json:"lock_minutes"`
}

type AdminTicketUpdateResult struct {
	ID                int64   `json:"id,omitempty"`
	TicketNumber      string  `json:"ticket_number"`
	Title             string  `json:"title,omitempty"`
	NotifiableUserIDs []int64 `json:"notifiable_user_ids,omitempty"`
}

type TakeOverAdminTicketInput struct {
	ActorID   int64  `json:"actor_id"`
	ActorName string `json:"actor_name"`
	ActorType string `json:"actor_type"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

type ReopenAdminTicketInput struct {
	ActorID   int64  `json:"actor_id"`
	ActorName string `json:"actor_name"`
	ActorType string `json:"actor_type"`
	Note      string `json:"note"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

type ticketStatus struct {
	ID        int64
	Name      string
	SystemKey sql.NullString
	Active    bool
}

func ValidateAdminTicketUpdate(input UpdateAdminTicketInput) map[string]string {
	errs := make(map[string]string)
	input.ActorName = strings.TrimSpace(input.ActorName)

	if input.ActorID < 1 {
		errs["actor_id"] = "Pengguna yang memperbarui tiket tidak valid."
	}
	if input.ActorName == "" || utf8.RuneCountInString(input.ActorName) > 100 {
		errs["actor_name"] = "Nama pengguna wajib diisi dan maksimal 100 karakter."
	}
	if input.ActorType != "Superadmin" && input.ActorType != "IT Staff" {
		errs["actor_type"] = "Peran pengguna tidak valid."
	}
	if input.StatusID < 1 {
		errs["status_id"] = "Pilih status tiket."
	}
	if input.LockMinutes < 1 || input.LockMinutes > 240 {
		errs["lock_minutes"] = "Durasi lock tiket tidak valid."
	}
	if input.PriorityID != nil && *input.PriorityID < 1 {
		errs["priority_id"] = "Prioritas tiket tidak valid."
	}
	if input.DepartmentID != nil && *input.DepartmentID < 1 {
		errs["department_id"] = "Departemen tiket tidak valid."
	}
	if input.PICID != nil && *input.PICID < 1 {
		errs["pic_id"] = "PIC tiket tidak valid."
	}
	if input.ResolutionNotes != nil {
		length := utf8.RuneCountInString(*input.ResolutionNotes)
		if length > 5000 {
			errs["resolution_notes"] = "Ringkasan penyelesaian maksimal 5000 karakter."
		}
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

	return errs
}

func (r *TicketRepository) UpdateAdminTicket(ctx context.Context, ticketID int64, input UpdateAdminTicketInput) (AdminTicketUpdateResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("ticket database is not configured")
	}
	if ticketID < 1 {
		return AdminTicketUpdateResult{}, ErrAdminTicketNotFound
	}
	if validationErrors := ValidateAdminTicketUpdate(input); len(validationErrors) > 0 {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: %v", ErrInvalidTicketUpdate, validationErrors)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("begin admin ticket update: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var (
		ticketNumber           string
		currentStatusID        int64
		currentStatusName      string
		currentSystemKey       sql.NullString
		currentPriorityID      sql.NullInt64
		currentPriority        sql.NullString
		currentDepartmentID    sql.NullInt64
		currentResolutionNotes sql.NullString
		currentResolvedAt      sql.NullTime
		currentLockedAt        sql.NullTime
		currentUpdatedBy       sql.NullString
		currentUpdatedAt       time.Time
		currentPICID           sql.NullInt64
		currentPICName         sql.NullString
		lockExpiresAt          sql.NullTime
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_number, t.status_id, s.name, s.system_key,
			t.priority_id, p.name, t.department_id, t.resolution_notes,
			t.resolved_at, t.locked_at, t.updated_by_name, t.updated_at,
			t.pic_id, u.name, t.lock_expires_at
		FROM tickets AS t
		JOIN statuses AS s ON s.id = t.status_id
		LEFT JOIN priorities AS p ON p.id = t.priority_id
		LEFT JOIN users AS u ON u.id = t.pic_id
		WHERE t.id = ?
		FOR UPDATE`, ticketID).Scan(
		&ticketNumber, &currentStatusID, &currentStatusName, &currentSystemKey,
		&currentPriorityID, &currentPriority, &currentDepartmentID,
		&currentResolutionNotes, &currentResolvedAt, &currentLockedAt,
		&currentUpdatedBy, &currentUpdatedAt, &currentPICID, &currentPICName,
		&lockExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketUpdateResult{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("load admin ticket for update: %w", err)
	}

	statuses, err := loadTicketStatuses(ctx, tx)
	if err != nil {
		return AdminTicketUpdateResult{}, err
	}
	currentStatus := ticketStatus{
		ID:        currentStatusID,
		Name:      currentStatusName,
		SystemKey: currentSystemKey,
	}
	targetStatus, ok := statuses[input.StatusID]
	if !ok || !isAllowedTicketStatus(currentStatus, targetStatus) {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Perubahan status tersebut tidak valid.", ErrInvalidTicketUpdate)
	}

	isResolving := isResolvedTicketStatus(targetStatus) && !isResolvedTicketStatus(currentStatus)
	if isResolving {
		if input.ResolutionNotes == nil || utf8.RuneCountInString(strings.TrimSpace(*input.ResolutionNotes)) < 5 {
			return AdminTicketUpdateResult{}, fmt.Errorf("%w: Ringkasan penyelesaian wajib diisi minimal 5 karakter.", ErrInvalidTicketUpdate)
		}
	}

	now := time.Now()
	isSuperadmin := input.ActorType == "Superadmin"
	isPIC := currentPICID.Valid && currentPICID.Int64 == input.ActorID
	isLockActive := currentPICID.Valid &&
		lockExpiresAt.Valid &&
		lockExpiresAt.Time.After(now) &&
		!isResolvedTicketStatus(currentStatus)

	if input.PICID != nil && !isSuperadmin && *input.PICID != input.ActorID {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Anda hanya dapat menugaskan diri sendiri sebagai PIC.", ErrAdminTicketDenied)
	}
	if isLockActive && !isPIC {
		picName := currentPICName.String
		if picName == "" {
			picName = "petugas lain"
		}
		expires := lockExpiresAt.Time.Format("02 Jan 2006, 15:04")
		message := fmt.Sprintf("Tiket sedang ditangani oleh %s hingga %s.", picName, expires)
		if isSuperadmin {
			message = fmt.Sprintf("%s Ambil alih tiket terlebih dahulu untuk melanjutkan.", message)
		}
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: %s", ErrAdminTicketDenied, message)
	}
	if !isSuperadmin {
		if isResolvedTicketStatus(currentStatus) {
			if !isPIC {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: Tiket sudah selesai dan hanya dapat diperbarui oleh PIC atau Superadmin.", ErrAdminTicketDenied)
			}
			if input.PICID == nil && currentPICID.Valid {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: Anda tidak dapat melepas PIC. Hanya Superadmin yang dapat menghapus penugasan.", ErrAdminTicketDenied)
			}
		} else if !currentPICID.Valid || isPIC {
			if input.PICID == nil && currentPICID.Valid {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: Anda tidak dapat melepas PIC. Hanya Superadmin yang dapat menghapus penugasan.", ErrAdminTicketDenied)
			}
		} else if input.PICID == nil || *input.PICID != input.ActorID {
			return AdminTicketUpdateResult{}, fmt.Errorf("%w: Masa penanganan PIC sebelumnya telah berakhir. Ambil alih tiket terlebih dahulu untuk melanjutkan.", ErrAdminTicketDenied)
		}
	}

	var newPriority sql.NullString
	if input.PriorityID != nil {
		if err := tx.QueryRowContext(ctx, `SELECT name FROM priorities WHERE id = ?`, *input.PriorityID).Scan(&newPriority); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: Prioritas tiket tidak ditemukan.", ErrInvalidTicketUpdate)
			}
			return AdminTicketUpdateResult{}, fmt.Errorf("load new ticket priority: %w", err)
		}
	}

	var newPICName sql.NullString
	if input.PICID != nil {
		if err := tx.QueryRowContext(ctx, `SELECT name FROM users WHERE id = ?`, *input.PICID).Scan(&newPICName); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return AdminTicketUpdateResult{}, fmt.Errorf("%w: PIC tiket tidak ditemukan.", ErrInvalidTicketUpdate)
			}
			return AdminTicketUpdateResult{}, fmt.Errorf("load new ticket PIC: %w", err)
		}
	}

	oldPICID := nullIntPointer(currentPICID)
	picChanged := !sameIntPointer(oldPICID, input.PICID)
	assignLock := picChanged && input.PICID != nil
	clearLock := picChanged && input.PICID == nil
	touchLock := !picChanged && input.PICID != nil && *input.PICID == input.ActorID
	lockExpires := now.Add(time.Duration(input.LockMinutes) * time.Minute)

	oldValues := map[string]any{
		"ticket_number":    ticketNumber,
		"status_id":        currentStatusID,
		"priority_id":      nullIntValue(currentPriorityID),
		"department_id":    nullIntValue(currentDepartmentID),
		"resolution_notes": nullStringValue(currentResolutionNotes),
		"resolved_at":      nullTimeValue(currentResolvedAt),
		"pic_id":           nullIntValue(currentPICID),
		"locked_at":        nullTimeValue(currentLockedAt),
		"lock_expires_at":  nullTimeValue(lockExpiresAt),
		"updated_by_name":  nullStringValue(currentUpdatedBy),
		"updated_at":       currentUpdatedAt,
	}
	newValues := make(map[string]any)
	if currentStatusID != input.StatusID {
		newValues["status_id"] = input.StatusID
	}
	if !sameIntPointer(nullIntPointer(currentPriorityID), input.PriorityID) {
		newValues["priority_id"] = input.PriorityID
	}
	if input.DepartmentIDProvided && !sameIntPointer(nullIntPointer(currentDepartmentID), input.DepartmentID) {
		newValues["department_id"] = input.DepartmentID
	}
	if picChanged {
		newValues["pic_id"] = input.PICID
	}
	if input.ResolutionNotes != nil &&
		(!currentResolutionNotes.Valid || currentResolutionNotes.String != *input.ResolutionNotes) {
		newValues["resolution_notes"] = *input.ResolutionNotes
	}
	if isResolving {
		newValues["resolved_at"] = now
	}
	if !currentUpdatedBy.Valid || currentUpdatedBy.String != input.ActorName {
		newValues["updated_by_name"] = input.ActorName
	}
	switch {
	case clearLock:
		newValues["locked_at"] = nil
		newValues["lock_expires_at"] = nil
	case assignLock || touchLock:
		newValues["locked_at"] = now
		newValues["lock_expires_at"] = lockExpires
	}
	if len(newValues) > 0 {
		newValues["updated_at"] = now
	}

	query := `
		UPDATE tickets
		SET status_id = ?, priority_id = ?, pic_id = ?, updated_by_name = ?, updated_at = ?`
	args := []any{input.StatusID, input.PriorityID, input.PICID, input.ActorName, now}
	if input.DepartmentIDProvided {
		query += `, department_id = ?`
		args = append(args, input.DepartmentID)
	}
	if input.ResolutionNotes != nil {
		query += `, resolution_notes = ?`
		args = append(args, *input.ResolutionNotes)
	}
	if isResolving {
		query += `, resolved_at = ?`
		args = append(args, now)
	}
	switch {
	case clearLock:
		query += `, locked_at = NULL, lock_expires_at = NULL`
	case assignLock || touchLock:
		query += `, locked_at = ?, lock_expires_at = ?`
		args = append(args, now, lockExpires)
	}
	query += ` WHERE id = ?`
	args = append(args, ticketID)
	if len(newValues) > 0 {
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return AdminTicketUpdateResult{}, fmt.Errorf("update admin ticket: %w", err)
		}
	}

	actorType := input.ActorType
	if currentStatusID != input.StatusID {
		action := "status_changed"
		var resolutionNotes any
		if isResolving {
			action = "ticket_resolved"
			if input.ResolutionNotes != nil {
				resolutionNotes = *input.ResolutionNotes
			}
		}
		if err := insertTicketHistory(ctx, tx, ticketID, input, actorType, action, "status", currentStatusName, targetStatus.Name, resolutionNotes, now); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}

	var oldPriorityID *int64
	if currentPriorityID.Valid {
		oldPriorityID = &currentPriorityID.Int64
	}
	if !sameIntPointer(oldPriorityID, input.PriorityID) {
		if err := insertTicketHistory(ctx, tx, ticketID, input, actorType, "priority_changed", "priority", currentPriority.String, newPriority.String, nil, now); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}
	if picChanged {
		oldName := currentPICName.String
		if oldName == "" {
			oldName = "Belum ditugaskan"
		}
		newName := newPICName.String
		if newName == "" {
			newName = "Tidak ada"
		}
		if err := insertTicketHistory(ctx, tx, ticketID, input, actorType, "pic_assigned", "pic", oldName, newName, nil, now); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}
	if input.Note != "" {
		if err := insertTicketHistory(ctx, tx, ticketID, input, actorType, "note_added", "note", "", input.Note, nil, now); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}
	if len(newValues) > 0 {
		if err := insertTicketActivityLog(
			ctx, tx, &input.ActorID, "ticket_updated", ticketID,
			fmt.Sprintf("Tiket %s diperbarui oleh %s", ticketNumber, input.ActorName),
			oldValues, newValues, input.IPAddress, input.UserAgent, now,
		); err != nil {
			return AdminTicketUpdateResult{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("commit admin ticket update: %w", err)
	}
	return AdminTicketUpdateResult{TicketNumber: ticketNumber}, nil
}

func (r *TicketRepository) TakeOverAdminTicket(ctx context.Context, ticketID int64, input TakeOverAdminTicketInput) (AdminTicketUpdateResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("ticket database is not configured")
	}
	input.ActorName = strings.TrimSpace(input.ActorName)
	if ticketID < 1 || input.ActorID < 1 || input.ActorName == "" ||
		utf8.RuneCountInString(input.ActorName) > 100 || input.ActorType != "Superadmin" ||
		len(input.IPAddress) > 45 || len(input.UserAgent) > 4096 {
		return AdminTicketUpdateResult{}, ErrInvalidTicketUpdate
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("begin ticket lock takeover: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var (
		ticketNumber  string
		statusName    string
		systemKey     sql.NullString
		picID         sql.NullInt64
		picName       sql.NullString
		lockedAt      sql.NullTime
		lockExpiresAt sql.NullTime
		updatedAt     time.Time
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_number, s.name, s.system_key, t.pic_id, u.name, t.locked_at, t.lock_expires_at, t.updated_at
		FROM tickets AS t
		JOIN statuses AS s ON s.id = t.status_id
		LEFT JOIN users AS u ON u.id = t.pic_id
		WHERE t.id = ?
		FOR UPDATE`, ticketID).Scan(
		&ticketNumber, &statusName, &systemKey, &picID, &picName, &lockedAt, &lockExpiresAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketUpdateResult{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("load ticket for lock takeover: %w", err)
	}

	status := ticketStatus{Name: statusName, SystemKey: systemKey}
	if !picID.Valid || picID.Int64 == input.ActorID || !lockExpiresAt.Valid ||
		!lockExpiresAt.Time.After(time.Now()) || isResolvedTicketStatus(status) {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Tiket tidak sedang dipegang petugas lain. Tidak ada lock yang perlu dilepas.", ErrAdminTicketDenied)
	}

	now := time.Now()
	if err := insertTicketHistory(ctx, tx, ticketID, UpdateAdminTicketInput{
		ActorID:   input.ActorID,
		ActorName: input.ActorName,
		ActorType: input.ActorType,
	}, input.ActorType, "lock_override", "lock", picName.String, "Lock dilepas oleh "+input.ActorName, nil, now); err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets
		SET locked_at = NULL, lock_expires_at = NULL, updated_at = ?
		WHERE id = ?`, now, ticketID); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("release ticket lock: %w", err)
	}
	if err := insertTicketActivityLog(
		ctx, tx, &input.ActorID, "ticket_updated", ticketID,
		fmt.Sprintf("Tiket %s diperbarui oleh %s", ticketNumber, input.ActorName),
		map[string]any{
			"pic_id":          picID.Int64,
			"locked_at":       nullTimeValue(lockedAt),
			"lock_expires_at": nullTimeValue(lockExpiresAt),
			"updated_at":      updatedAt,
		},
		map[string]any{
			"locked_at":       nil,
			"lock_expires_at": nil,
			"updated_at":      now,
		},
		input.IPAddress, input.UserAgent, now,
	); err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("commit ticket lock takeover: %w", err)
	}

	return AdminTicketUpdateResult{TicketNumber: ticketNumber}, nil
}

func (r *TicketRepository) ReopenAdminTicket(ctx context.Context, ticketID int64, input ReopenAdminTicketInput) (AdminTicketUpdateResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("ticket database is not configured")
	}
	input.ActorName = strings.TrimSpace(input.ActorName)
	if ticketID < 1 || input.ActorID < 1 || input.ActorName == "" ||
		utf8.RuneCountInString(input.ActorName) > 100 || input.ActorType != "Superadmin" ||
		utf8.RuneCountInString(input.Note) > 2000 || len(input.IPAddress) > 45 || len(input.UserAgent) > 4096 {
		return AdminTicketUpdateResult{}, ErrInvalidTicketUpdate
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("begin admin ticket reopen: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var (
		ticketNumber  string
		currentStatus ticketStatus
		resolvedAt    sql.NullTime
		closedAt      sql.NullTime
		updatedBy     sql.NullString
		updatedAt     time.Time
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_number, s.id, s.name, s.system_key, s.is_active,
			t.resolved_at, t.closed_at, t.updated_by_name, t.updated_at
		FROM tickets AS t
		JOIN statuses AS s ON s.id = t.status_id
		WHERE t.id = ?
		FOR UPDATE`, ticketID).Scan(
		&ticketNumber, &currentStatus.ID, &currentStatus.Name, &currentStatus.SystemKey,
		&currentStatus.Active, &resolvedAt, &closedAt, &updatedBy, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketUpdateResult{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("load admin ticket for reopen: %w", err)
	}
	if !isResolvedTicketStatus(currentStatus) {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Hanya tiket yang sudah diselesaikan yang dapat dibuka kembali.", ErrAdminTicketDenied)
	}

	targetStatus, err := loadReopenTargetStatus(ctx, tx)
	if err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if targetStatus == nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("%w: Belum ada status aktif untuk membuka kembali tiket.", ErrAdminTicketDenied)
	}

	now := time.Now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets
		SET status_id = ?, resolved_at = NULL, closed_at = NULL,
			updated_by_name = ?, updated_at = ?
		WHERE id = ?`, targetStatus.ID, input.ActorName, now, ticketID); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("reopen admin ticket: %w", err)
	}

	if err := insertTicketHistory(ctx, tx, ticketID, UpdateAdminTicketInput{
		ActorID:   input.ActorID,
		ActorName: input.ActorName,
		ActorType: input.ActorType,
	}, input.ActorType, "ticket_reopened", "status", currentStatus.Name, targetStatus.Name, nullableText(input.Note), now); err != nil {
		return AdminTicketUpdateResult{}, err
	}
	if err := insertTicketActivityLog(
		ctx, tx, &input.ActorID, "ticket_updated", ticketID,
		fmt.Sprintf("Tiket %s dibuka kembali oleh %s", ticketNumber, input.ActorName),
		map[string]any{
			"status_id":       currentStatus.ID,
			"resolved_at":     nullTimeValue(resolvedAt),
			"closed_at":       nullTimeValue(closedAt),
			"updated_by_name": nullStringValue(updatedBy),
			"updated_at":      updatedAt,
		},
		map[string]any{
			"status_id":       targetStatus.ID,
			"resolved_at":     nil,
			"closed_at":       nil,
			"updated_by_name": input.ActorName,
			"updated_at":      now,
		},
		input.IPAddress, input.UserAgent, now,
	); err != nil {
		return AdminTicketUpdateResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return AdminTicketUpdateResult{}, fmt.Errorf("commit admin ticket reopen: %w", err)
	}
	return AdminTicketUpdateResult{TicketNumber: ticketNumber}, nil
}

func loadReopenTargetStatus(ctx context.Context, tx *sql.Tx) (*ticketStatus, error) {
	for _, systemKey := range []string{"in_progress", "open"} {
		var status ticketStatus
		err := tx.QueryRowContext(ctx, `
			SELECT id, name
			FROM statuses
			WHERE is_active = 1 AND system_key = ?
			LIMIT 1`, systemKey).Scan(&status.ID, &status.Name)
		if err == nil {
			return &status, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("load active %s status for reopen: %w", systemKey, err)
		}
	}

	var status ticketStatus
	query := `
		SELECT id, name
		FROM statuses
		WHERE is_active = 1 AND (system_key IS NULL OR system_key <> 'resolved')
		ORDER BY ` + "`order`" + `, id
		LIMIT 1`
	err := tx.QueryRowContext(ctx, query).Scan(&status.ID, &status.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load fallback status for reopen: %w", err)
	}
	return &status, nil
}

func loadTicketStatuses(ctx context.Context, tx *sql.Tx) (map[int64]ticketStatus, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, name, system_key, is_active FROM statuses`)
	if err != nil {
		return nil, fmt.Errorf("load ticket statuses: %w", err)
	}
	defer rows.Close()

	statuses := make(map[int64]ticketStatus)
	for rows.Next() {
		var status ticketStatus
		if err := rows.Scan(&status.ID, &status.Name, &status.SystemKey, &status.Active); err != nil {
			return nil, fmt.Errorf("scan ticket status: %w", err)
		}
		statuses[status.ID] = status
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read ticket statuses: %w", err)
	}
	return statuses, nil
}

func isAllowedTicketStatus(current, target ticketStatus) bool {
	if target.ID == current.ID {
		return true
	}
	if !target.Active || isResolvedTicketStatus(current) {
		return false
	}

	transitions := map[string][]string{
		"open":        {"in_progress", "waiting", "resolved"},
		"in_progress": {"waiting", "resolved"},
		"waiting":     {"in_progress", "resolved"},
		"resolved":    {},
	}
	currentKey := ""
	if current.SystemKey.Valid {
		currentKey = current.SystemKey.String
	}
	allowedKeys, hasWorkflow := transitions[currentKey]
	if !current.SystemKey.Valid || !hasWorkflow {
		return true
	}
	if !target.SystemKey.Valid {
		return true
	}
	if target.SystemKey.String == currentKey {
		return true
	}
	for _, key := range allowedKeys {
		if target.SystemKey.String == key {
			return true
		}
	}
	return false
}

func isResolvedTicketStatus(status ticketStatus) bool {
	if status.SystemKey.Valid {
		return status.SystemKey.String == "resolved"
	}
	return status.Name == "Resolved" || status.Name == "Closed"
}

func insertTicketHistory(ctx context.Context, tx *sql.Tx, ticketID int64, input UpdateAdminTicketInput, actorType, action, field string, oldValue, newValue string, resolutionNotes any, createdAt time.Time) error {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_histories (
			ticket_id, actor_name, actor_type, action, field_changed,
			old_value, new_value, resolution_notes, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ticketID, input.ActorName, actorType, action, field,
		nullableText(oldValue), nullableText(newValue), resolutionNotes, createdAt,
	); err != nil {
		return fmt.Errorf("insert ticket history: %w", err)
	}
	return nil
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullIntPointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func nullIntValue(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

func nullStringValue(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullTimeValue(value sql.NullTime) any {
	if !value.Valid {
		return nil
	}
	return value.Time
}

func sameIntPointer(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
