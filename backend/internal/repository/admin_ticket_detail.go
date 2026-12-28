package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type AdminTicketDetail struct {
	Ticket           AdminTicketDetailTicket `json:"ticket"`
	Priorities       []AdminTicketPriority   `json:"priorities"`
	Statuses         []AdminTicketStatus     `json:"statuses"`
	AllowedStatusIDs []int64                 `json:"allowed_status_ids"`
	Departments      []AdminTicketDepartment `json:"departments"`
	PICUsers         []AdminTicketPIC        `json:"picUsers"`
	Lock             AdminTicketLock         `json:"lock"`
}

type AdminTicketDetailTicket struct {
	ID                 int64                   `json:"id"`
	TicketNumber       string                  `json:"ticket_number"`
	Title              string                  `json:"title"`
	Description        string                  `json:"description"`
	ReporterName       string                  `json:"reporter_name"`
	ReporterDepartment string                  `json:"reporter_department"`
	ReporterFloor      *string                 `json:"reporter_floor"`
	Location           *string                 `json:"location"`
	CreatedByName      string                  `json:"created_by_name"`
	CreatedByType      string                  `json:"created_by_type"`
	UpdatedByName      *string                 `json:"updated_by_name"`
	PIC                *AdminTicketPIC         `json:"pic"`
	PriorityID         *int64                  `json:"priority_id"`
	StatusID           int64                   `json:"status_id"`
	ResolutionNotes    *string                 `json:"resolution_notes"`
	CreatedAt          string                  `json:"created_at"`
	UpdatedAt          string                  `json:"updated_at"`
	ResolvedAt         *string                 `json:"resolved_at"`
	ClosedAt           *string                 `json:"closed_at"`
	Category           *AdminTicketCategory    `json:"category"`
	Priority           *AdminTicketPriority    `json:"priority"`
	Status             AdminTicketDetailStatus `json:"status"`
	CanBeResolved      bool                    `json:"can_be_resolved"`
	IsResolved         bool                    `json:"is_resolved"`
	ResolutionProof    *AdminTicketProof       `json:"resolution_proof"`
	Histories          []AdminTicketHistory    `json:"histories"`
}

type AdminTicketDetailStatus struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	SystemKey  *string `json:"system_key"`
	Order      int     `json:"order"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type AdminTicketProof struct {
	ID           int64  `json:"id"`
	OriginalName string `json:"original_name"`
	MIMEType     string `json:"mime_type"`
	SizeBytes    *int64 `json:"size_bytes,omitempty"`
	URL          string `json:"url"`
}

type AdminTicketProofFile struct {
	Disk         string
	Path         string
	OriginalName string
	MIMEType     string
}

var ErrAdminTicketProofNotFound = errors.New("admin ticket proof not found")

type AdminTicketHistory struct {
	ID              int64             `json:"id"`
	ActorName       string            `json:"actor_name"`
	ActorType       string            `json:"actor_type"`
	Action          string            `json:"action"`
	FieldChanged    *string           `json:"field_changed"`
	OldValue        *string           `json:"old_value"`
	NewValue        *string           `json:"new_value"`
	ResolutionNotes *string           `json:"resolution_notes"`
	Proof           *AdminTicketProof `json:"proof"`
	CreatedAt       string            `json:"created_at"`
}

type AdminTicketLock struct {
	IsLocked         bool            `json:"is_locked"`
	IsExpired        bool            `json:"is_expired"`
	IsTerminal       bool            `json:"is_terminal"`
	IsOwner          bool            `json:"is_owner"`
	LockedBy         *AdminTicketPIC `json:"locked_by"`
	LockedAt         *string         `json:"locked_at"`
	ExpiresAt        *string         `json:"expires_at"`
	CanEdit          bool            `json:"can_edit"`
	CanTakeOver      bool            `json:"can_take_over"`
	CanForceTakeOver bool            `json:"can_force_take_over"`
	LockMinutes      int             `json:"lock_minutes"`
}

func (r *TicketRepository) GetAdminTicket(
	ctx context.Context,
	ticketID int64,
	user AuthenticatedUser,
) (AdminTicketDetail, error) {
	if r == nil || r.db == nil {
		return AdminTicketDetail{}, fmt.Errorf("ticket database is not configured")
	}
	if ticketID < 1 {
		return AdminTicketDetail{}, ErrAdminTicketNotFound
	}

	var ticket AdminTicketDetailTicket
	var reporterFloor, location, updatedBy, resolutionNotes sql.NullString
	var picID, categoryID, priorityID sql.NullInt64
	var picName, categoryName, priorityName sql.NullString
	var priorityLevel sql.NullInt64
	var priorityColorToken, priorityColorHex sql.NullString
	var statusSystemKey, statusColorHex sql.NullString
	var resolvedAt, closedAt, lockedAt, lockExpiresAt sql.NullTime
	var createdAt, updatedAt time.Time
	var statusID int64
	var statusName, statusColorToken string
	var statusOrder int

	err := r.db.QueryRowContext(ctx, `
		SELECT
			t.id, t.ticket_number, t.title, t.description,
			t.reporter_name, t.reporter_department, t.reporter_floor, t.location,
			t.created_by_name, t.created_by_type, t.updated_by_name, t.resolution_notes,
			t.created_at, t.updated_at, t.resolved_at, t.closed_at,
			c.id, c.name,
			p.id, p.name, p.level, p.color_token, p.color_hex,
			s.id, s.name, s.system_key, s.`+"`order`"+`, s.color_token, s.color_hex,
			t.pic_id, u.name, t.locked_at, t.lock_expires_at
		FROM tickets AS t
		LEFT JOIN categories AS c ON c.id = t.category_id
		LEFT JOIN priorities AS p ON p.id = t.priority_id
		LEFT JOIN statuses AS s ON s.id = t.status_id
		LEFT JOIN users AS u ON u.id = t.pic_id
		WHERE t.id = ?
		LIMIT 1`, ticketID,
	).Scan(
		&ticket.ID, &ticket.TicketNumber, &ticket.Title, &ticket.Description,
		&ticket.ReporterName, &ticket.ReporterDepartment, &reporterFloor, &location,
		&ticket.CreatedByName, &ticket.CreatedByType, &updatedBy, &resolutionNotes,
		&createdAt, &updatedAt, &resolvedAt, &closedAt,
		&categoryID, &categoryName,
		&priorityID, &priorityName, &priorityLevel, &priorityColorToken, &priorityColorHex,
		&statusID, &statusName, &statusSystemKey, &statusOrder, &statusColorToken, &statusColorHex,
		&picID, &picName, &lockedAt, &lockExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketDetail{}, ErrAdminTicketNotFound
	}
	if err != nil {
		return AdminTicketDetail{}, fmt.Errorf("query admin ticket detail: %w", err)
	}

	ticket.ReporterFloor = nullStringPointer(reporterFloor)
	ticket.Location = nullStringPointer(location)
	ticket.UpdatedByName = nullStringPointer(updatedBy)
	ticket.PriorityID = nullIntPointer(priorityID)
	ticket.StatusID = statusID
	ticket.ResolutionNotes = nullStringPointer(resolutionNotes)
	ticket.CreatedAt = createdAt.Format("02 Jan 2006, 15:04")
	ticket.UpdatedAt = updatedAt.Format("02 Jan 2006, 15:04")
	ticket.ResolvedAt = formattedNullableTime(resolvedAt)
	ticket.ClosedAt = formattedNullableTime(closedAt)
	if categoryID.Valid {
		ticket.Category = &AdminTicketCategory{ID: categoryID.Int64, Name: categoryName.String}
	}
	if priorityID.Valid {
		ticket.Priority = &AdminTicketPriority{
			ID:         priorityID.Int64,
			Name:       priorityName.String,
			Level:      int(priorityLevel.Int64),
			ColorToken: priorityColorToken.String,
			ColorHex:   nullStringPointer(priorityColorHex),
		}
	}
	ticket.Status = AdminTicketDetailStatus{
		ID:         statusID,
		Name:       statusName,
		SystemKey:  nullStringPointer(statusSystemKey),
		Order:      statusOrder,
		ColorToken: statusColorToken,
		ColorHex:   nullStringPointer(statusColorHex),
	}
	if picID.Valid {
		ticket.PIC = &AdminTicketPIC{ID: picID.Int64, Name: picName.String}
	}
	ticket.IsResolved = isResolvedTicketStatus(ticketStatus{Name: statusName, SystemKey: statusSystemKey})

	canBeResolved, err := r.adminTicketCanBeResolved(ctx, statusSystemKey, statusName)
	if err != nil {
		return AdminTicketDetail{}, err
	}
	ticket.CanBeResolved = canBeResolved

	detail := AdminTicketDetail{Ticket: ticket}
	if err := r.loadAdminTicketProofs(ctx, ticketID, &detail.Ticket); err != nil {
		return AdminTicketDetail{}, err
	}
	if detail.Ticket.Histories, err = r.adminTicketHistories(ctx, ticketID); err != nil {
		return AdminTicketDetail{}, err
	}
	if detail.Priorities, err = r.activeAdminTicketPriorities(ctx); err != nil {
		return AdminTicketDetail{}, err
	}
	if detail.Statuses, err = r.activeAdminTicketStatuses(ctx); err != nil {
		return AdminTicketDetail{}, err
	}
	if !containsAdminTicketStatus(detail.Statuses, ticket.Status.ID) {
		detail.Statuses = insertAdminTicketStatus(detail.Statuses, AdminTicketStatus{
			ID:         ticket.Status.ID,
			Name:       ticket.Status.Name,
			SystemKey:  ticket.Status.SystemKey,
			Order:      ticket.Status.Order,
			ColorToken: ticket.Status.ColorToken,
			ColorHex:   ticket.Status.ColorHex,
		})
	}
	detail.AllowedStatusIDs = allowedAdminTicketStatusIDs(ticket.Status, detail.Statuses)
	if detail.Departments, err = r.activeAdminTicketDepartments(ctx); err != nil {
		return AdminTicketDetail{}, err
	}
	if detail.PICUsers, err = r.activeAdminTicketPICUsers(ctx); err != nil {
		return AdminTicketDetail{}, err
	}
	detail.Lock = adminTicketLock(user, ticket.PIC, picID, lockedAt, lockExpiresAt, ticket.IsResolved, r.lockMinutes())
	return detail, nil
}

func containsAdminTicketStatus(statuses []AdminTicketStatus, statusID int64) bool {
	for _, status := range statuses {
		if status.ID == statusID {
			return true
		}
	}
	return false
}

func insertAdminTicketStatus(statuses []AdminTicketStatus, status AdminTicketStatus) []AdminTicketStatus {
	for index, existing := range statuses {
		if status.Order < existing.Order {
			statuses = append(statuses, AdminTicketStatus{})
			copy(statuses[index+1:], statuses[index:])
			statuses[index] = status
			return statuses
		}
	}
	return append(statuses, status)
}

func allowedAdminTicketStatusIDs(current AdminTicketDetailStatus, statuses []AdminTicketStatus) []int64 {
	currentStatus := ticketStatus{
		ID:        current.ID,
		Name:      current.Name,
		SystemKey: nullableTicketStatusKey(current.SystemKey),
	}
	allowed := make([]int64, 0, len(statuses))
	for _, status := range statuses {
		target := ticketStatus{
			ID:        status.ID,
			Name:      status.Name,
			SystemKey: nullableTicketStatusKey(status.SystemKey),
			Active:    true,
		}
		if isAllowedTicketStatus(currentStatus, target) {
			allowed = append(allowed, status.ID)
		}
	}
	return allowed
}

func nullableTicketStatusKey(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func (r *TicketRepository) loadAdminTicketProofs(ctx context.Context, ticketID int64, ticket *AdminTicketDetailTicket) error {
	var proof AdminTicketProof
	var sizeBytes int64
	err := r.db.QueryRowContext(ctx, `
		SELECT id, original_name, mime_type, size_bytes
		FROM ticket_attachments
		WHERE ticket_id = ? AND purpose = 'resolution_proof'
		ORDER BY id DESC
		LIMIT 1`, ticketID,
	).Scan(&proof.ID, &proof.OriginalName, &proof.MIMEType, &sizeBytes)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("query admin ticket resolution proof: %w", err)
	}
	if err == nil {
		proof.SizeBytes = &sizeBytes
		proof.URL = fmt.Sprintf("/admin/tiket/%d/bukti/%d", ticketID, proof.ID)
		ticket.ResolutionProof = &proof
	}
	return nil
}

func (r *TicketRepository) GetAdminTicketProofFile(ctx context.Context, ticketID, attachmentID int64) (AdminTicketProofFile, error) {
	if r == nil || r.db == nil {
		return AdminTicketProofFile{}, fmt.Errorf("ticket database is not configured")
	}

	var proof AdminTicketProofFile
	err := r.db.QueryRowContext(ctx, `
		SELECT disk, path, original_name, mime_type
		FROM ticket_attachments
		WHERE id = ? AND ticket_id = ? AND purpose = 'resolution_proof'`,
		attachmentID, ticketID,
	).Scan(&proof.Disk, &proof.Path, &proof.OriginalName, &proof.MIMEType)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminTicketProofFile{}, ErrAdminTicketProofNotFound
	}
	if err != nil {
		return AdminTicketProofFile{}, fmt.Errorf("query admin ticket proof file: %w", err)
	}
	return proof, nil
}

func (r *TicketRepository) adminTicketHistories(ctx context.Context, ticketID int64) ([]AdminTicketHistory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			h.id, h.actor_name, h.actor_type, h.action, h.field_changed,
			h.old_value, h.new_value, h.resolution_notes, h.created_at,
			a.id, a.original_name, a.mime_type
		FROM ticket_histories AS h
		LEFT JOIN ticket_attachments AS a ON a.id = h.proof_attachment_id
		WHERE h.ticket_id = ?
		ORDER BY h.created_at DESC, h.id DESC`, ticketID)
	if err != nil {
		return nil, fmt.Errorf("query admin ticket history: %w", err)
	}
	defer rows.Close()

	histories := make([]AdminTicketHistory, 0)
	for rows.Next() {
		var item AdminTicketHistory
		var fieldChanged, oldValue, newValue, notes sql.NullString
		var proofID sql.NullInt64
		var proofName, proofMIME sql.NullString
		var createdAt time.Time
		if err := rows.Scan(
			&item.ID, &item.ActorName, &item.ActorType, &item.Action, &fieldChanged,
			&oldValue, &newValue, &notes, &createdAt,
			&proofID, &proofName, &proofMIME,
		); err != nil {
			return nil, fmt.Errorf("scan admin ticket history: %w", err)
		}
		item.FieldChanged = nullStringPointer(fieldChanged)
		item.OldValue = nullStringPointer(oldValue)
		item.NewValue = nullStringPointer(newValue)
		item.ResolutionNotes = nullStringPointer(notes)
		item.CreatedAt = createdAt.Format("02 Jan 2006, 15:04")
		if proofID.Valid {
			item.Proof = &AdminTicketProof{
				ID:           proofID.Int64,
				OriginalName: proofName.String,
				MIMEType:     proofMIME.String,
				URL:          fmt.Sprintf("/admin/tiket/%d/proof/%d", ticketID, proofID.Int64),
			}
		}
		histories = append(histories, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin ticket history: %w", err)
	}
	return histories, nil
}

func (r *TicketRepository) activeAdminTicketPriorities(ctx context.Context) ([]AdminTicketPriority, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, level, color_token, color_hex
		FROM priorities
		WHERE is_active = 1
		ORDER BY level`)
	if err != nil {
		return nil, fmt.Errorf("query active admin ticket priorities: %w", err)
	}
	defer rows.Close()
	items := make([]AdminTicketPriority, 0)
	for rows.Next() {
		var item AdminTicketPriority
		var colorHex sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &item.Level, &item.ColorToken, &colorHex); err != nil {
			return nil, fmt.Errorf("scan active admin ticket priority: %w", err)
		}
		item.ColorHex = nullStringPointer(colorHex)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read active admin ticket priorities: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) activeAdminTicketStatuses(ctx context.Context) ([]AdminTicketStatus, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, system_key, `+"`order`"+`, color_token, color_hex
		FROM statuses
		WHERE is_active = 1
		ORDER BY `+"`order`")
	if err != nil {
		return nil, fmt.Errorf("query active admin ticket statuses: %w", err)
	}
	defer rows.Close()
	items := make([]AdminTicketStatus, 0)
	for rows.Next() {
		var item AdminTicketStatus
		var systemKey, colorHex sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &systemKey, &item.Order, &item.ColorToken, &colorHex); err != nil {
			return nil, fmt.Errorf("scan active admin ticket status: %w", err)
		}
		item.SystemKey = nullStringPointer(systemKey)
		item.ColorHex = nullStringPointer(colorHex)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read active admin ticket statuses: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) activeAdminTicketDepartments(ctx context.Context) ([]AdminTicketDepartment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, code
		FROM departemen
		WHERE is_active = 1
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("query active admin ticket departments: %w", err)
	}
	defer rows.Close()
	items := make([]AdminTicketDepartment, 0)
	for rows.Next() {
		var item AdminTicketDepartment
		var code sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &code); err != nil {
			return nil, fmt.Errorf("scan active admin ticket department: %w", err)
		}
		item.Code = nullStringPointer(code)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read active admin ticket departments: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) activeAdminTicketPICUsers(ctx context.Context) ([]AdminTicketPIC, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT users.id, users.name
		FROM users
		JOIN model_has_roles ON model_has_roles.model_id = users.id
			AND model_has_roles.model_type = ?
		JOIN roles ON roles.id = model_has_roles.role_id
		WHERE roles.guard_name = 'web' AND roles.name IN ('Superadmin', 'IT Staff')
		ORDER BY users.name, users.id`, userModelType)
	if err != nil {
		return nil, fmt.Errorf("query admin ticket PIC users: %w", err)
	}
	defer rows.Close()
	items := make([]AdminTicketPIC, 0)
	for rows.Next() {
		var item AdminTicketPIC
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, fmt.Errorf("scan admin ticket PIC user: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin ticket PIC users: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) adminTicketCanBeResolved(
	ctx context.Context,
	statusSystemKey sql.NullString,
	statusName string,
) (bool, error) {
	resolvable := statusSystemKey.Valid &&
		(statusSystemKey.String == "open" || statusSystemKey.String == "in_progress" || statusSystemKey.String == "waiting")
	if !resolvable {
		return false, nil
	}
	var exists int
	err := r.db.QueryRowContext(ctx, `
		SELECT 1
		FROM statuses
		WHERE is_active = 1
			AND (system_key = 'resolved' OR (system_key IS NULL AND name = 'Resolved'))
		LIMIT 1`).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check admin ticket resolution status: %w", err)
	}
	return !isResolvedTicketStatus(ticketStatus{Name: statusName, SystemKey: statusSystemKey}), nil
}

func adminTicketLock(
	user AuthenticatedUser,
	pic *AdminTicketPIC,
	picID sql.NullInt64,
	lockedAt, expiresAt sql.NullTime,
	isTerminal bool,
	lockMinutes int,
) AdminTicketLock {
	now := time.Now()
	isOwner := user.ID > 0 && picID.Valid && picID.Int64 == user.ID
	isExpired := expiresAt.Valid && !now.Before(expiresAt.Time)
	isLocked := picID.Valid && expiresAt.Valid && now.Before(expiresAt.Time) && !isTerminal
	isSuperadmin := userHasRole(user, "Superadmin")
	isStaff := isSuperadmin || userHasRole(user, "IT Staff")
	lock := AdminTicketLock{
		IsLocked:         isLocked,
		IsExpired:        isExpired,
		IsTerminal:       isTerminal,
		IsOwner:          isOwner,
		CanEdit:          isStaff && (isOwner || (!isLocked && (isSuperadmin || !isTerminal))),
		CanTakeOver:      isStaff && !isSuperadmin && !isTerminal && picID.Valid && !isOwner && (!expiresAt.Valid || isExpired),
		CanForceTakeOver: isSuperadmin && isLocked && !isOwner,
		LockMinutes:      lockMinutes,
	}
	if pic != nil {
		lock.LockedBy = pic
	}
	lock.LockedAt = formattedNullableTime(lockedAt)
	lock.ExpiresAt = formattedNullableTime(expiresAt)
	return lock
}

func userHasRole(user AuthenticatedUser, role string) bool {
	for _, current := range user.Roles {
		if current == role {
			return true
		}
	}
	return false
}

func formattedNullableTime(value sql.NullTime) *string {
	if !value.Valid {
		return nil
	}
	formatted := value.Time.Format("02 Jan 2006, 15:04")
	return &formatted
}
