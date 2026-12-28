package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidAdminTicketCreate = errors.New("invalid admin ticket creation")

type CreateAdminTicketInput struct {
	ActorID            int64  `json:"actor_id"`
	ActorName          string `json:"actor_name"`
	ActorType          string `json:"actor_type"`
	IPAddress          string `json:"ip_address"`
	UserAgent          string `json:"user_agent"`
	ReporterName       string `json:"reporter_name"`
	ReporterDepartment string `json:"reporter_department"`
	ReporterFloor      string `json:"reporter_floor"`
	Location           string `json:"location"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	CategoryID         int64  `json:"category_id"`
	DepartmentID       *int64 `json:"department_id"`
	PriorityID         *int64 `json:"priority_id"`
	PICID              *int64 `json:"pic_id"`
	StatusID           *int64 `json:"status_id"`
}

type AdminTicketCreateResult struct {
	ID                int64   `json:"id"`
	TicketNumber      string  `json:"ticket_number"`
	Title             string  `json:"title"`
	ReporterName      string  `json:"reporter_name"`
	NotifiableUserIDs []int64 `json:"notifiable_user_ids"`
	UnreadCount       int64   `json:"unread_count"`
}

type AdminTicketCreateOptions struct {
	Categories  []Category              `json:"categories"`
	Departments []AdminTicketDepartment `json:"departments"`
	Priorities  []AdminTicketPriority   `json:"priorities"`
	Statuses    []AdminTicketStatus     `json:"statuses"`
	PICUsers    []AdminTicketPIC        `json:"picUsers"`
}

func (r *TicketRepository) GetAdminTicketCreateOptions(ctx context.Context) (AdminTicketCreateOptions, error) {
	if r == nil || r.db == nil {
		return AdminTicketCreateOptions{}, fmt.Errorf("ticket database is not configured")
	}
	options := AdminTicketCreateOptions{}
	var err error
	if options.Categories, err = r.GetActiveCategories(ctx); err != nil {
		return AdminTicketCreateOptions{}, err
	}
	if options.Departments, err = r.activeAdminTicketDepartments(ctx); err != nil {
		return AdminTicketCreateOptions{}, err
	}
	if options.Priorities, err = r.activeAdminTicketPriorities(ctx); err != nil {
		return AdminTicketCreateOptions{}, err
	}
	if options.Statuses, err = r.activeAdminTicketStatuses(ctx); err != nil {
		return AdminTicketCreateOptions{}, err
	}
	if options.PICUsers, err = r.activeAdminTicketPICUsers(ctx); err != nil {
		return AdminTicketCreateOptions{}, err
	}
	return options, nil
}

func ValidateAdminTicketCreate(input CreateAdminTicketInput) map[string]string {
	errs := make(map[string]string)
	if input.ActorID < 1 {
		errs["actor_id"] = "Pengguna yang mencatat tiket tidak valid."
	}
	if name := strings.TrimSpace(input.ActorName); name == "" || utf8.RuneCountInString(name) > 100 {
		errs["actor_name"] = "Nama pengguna wajib diisi dan maksimal 100 karakter."
	}
	if input.ActorType != "Superadmin" && input.ActorType != "IT Staff" {
		errs["actor_type"] = "Peran pengguna tidak valid."
	}
	if name := strings.TrimSpace(input.ReporterName); name == "" || utf8.RuneCountInString(name) > 100 {
		errs["reporter_name"] = "Nama karyawan pelapor wajib diisi dan maksimal 100 karakter."
	}
	if department := strings.TrimSpace(input.ReporterDepartment); department == "" || utf8.RuneCountInString(department) > 100 {
		errs["reporter_department"] = "Departemen pelapor wajib diisi dan maksimal 100 karakter."
	}
	if utf8.RuneCountInString(input.ReporterFloor) > 50 {
		errs["reporter_floor"] = "Lantai tidak boleh lebih dari 50 karakter."
	}
	if utf8.RuneCountInString(input.Location) > 100 {
		errs["location"] = "Lokasi tidak boleh lebih dari 100 karakter."
	}
	if title := strings.TrimSpace(input.Title); title == "" || utf8.RuneCountInString(title) > 200 {
		errs["title"] = "Judul kendala wajib diisi dan maksimal 200 karakter."
	}
	descriptionLength := utf8.RuneCountInString(strings.TrimSpace(input.Description))
	if descriptionLength < 10 {
		errs["description"] = "Deskripsi kendala wajib diisi minimal 10 karakter."
	} else if descriptionLength > 5000 {
		errs["description"] = "Deskripsi kendala maksimal 5000 karakter."
	}
	if input.CategoryID < 1 {
		errs["category_id"] = "Pilih kategori kendala."
	}
	for field, id := range map[string]*int64{
		"department_id": input.DepartmentID,
		"priority_id":   input.PriorityID,
		"pic_id":        input.PICID,
		"status_id":     input.StatusID,
	} {
		if id != nil && *id < 1 {
			errs[field] = "Nilai pilihan tidak valid."
		}
	}
	if len(input.IPAddress) > 45 {
		errs["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		errs["user_agent"] = "Informasi browser terlalu panjang."
	}
	return errs
}

func (r *TicketRepository) CreateAdminTicket(ctx context.Context, input CreateAdminTicketInput) (AdminTicketCreateResult, error) {
	if r == nil || r.db == nil {
		return AdminTicketCreateResult{}, fmt.Errorf("ticket database is not configured")
	}
	input.ActorName = strings.TrimSpace(input.ActorName)
	input.ReporterName = strings.TrimSpace(input.ReporterName)
	input.ReporterDepartment = strings.TrimSpace(input.ReporterDepartment)
	input.ReporterFloor = strings.TrimSpace(input.ReporterFloor)
	input.Location = strings.TrimSpace(input.Location)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if validationErrors := ValidateAdminTicketCreate(input); len(validationErrors) > 0 {
		return AdminTicketCreateResult{}, fmt.Errorf("%w: %v", ErrInvalidAdminTicketCreate, validationErrors)
	}
	if input.ActorType != "Superadmin" && input.PICID != nil && *input.PICID != input.ActorID {
		return AdminTicketCreateResult{}, fmt.Errorf("%w: Anda hanya dapat menugaskan diri sendiri sebagai PIC.", ErrAdminTicketDenied)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("begin admin ticket creation: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var allocatorID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM statuses ORDER BY id LIMIT 1 FOR UPDATE`).Scan(&allocatorID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminTicketCreateResult{}, ErrNoTicketStatus
		}
		return AdminTicketCreateResult{}, fmt.Errorf("lock ticket number allocator: %w", err)
	}

	var categoryID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM categories WHERE id = ? AND is_active = 1 FOR UPDATE`,
		input.CategoryID,
	).Scan(&categoryID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminTicketCreateResult{}, ErrCategoryUnavailable
		}
		return AdminTicketCreateResult{}, fmt.Errorf("validate admin ticket category: %w", err)
	}
	if err := validateOptionalAdminTicketRelation(ctx, tx, "departemen", input.DepartmentID); err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("validate admin ticket department: %w", err)
	}
	if err := validateOptionalAdminTicketRelation(ctx, tx, "priorities", input.PriorityID); err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("validate admin ticket priority: %w", err)
	}
	if err := validateOptionalAdminTicketRelation(ctx, tx, "users", input.PICID); err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("validate admin ticket PIC: %w", err)
	}

	statusID, statusName, err := defaultTicketStatus(ctx, tx)
	if err != nil {
		return AdminTicketCreateResult{}, err
	}
	if input.StatusID != nil {
		if err := tx.QueryRowContext(ctx, `SELECT id, name FROM statuses WHERE id = ?`, *input.StatusID).Scan(&statusID, &statusName); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return AdminTicketCreateResult{}, fmt.Errorf("%w: status_id", ErrInvalidAdminTicketCreate)
			}
			return AdminTicketCreateResult{}, fmt.Errorf("validate admin ticket status: %w", err)
		}
	}

	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("load application timezone: %w", err)
	}
	now := time.Now().In(location)
	ticketNumber, err := nextTicketNumber(ctx, tx, now)
	if err != nil {
		return AdminTicketCreateResult{}, err
	}

	var lockedAt, lockExpiresAt any
	if input.PICID != nil {
		lockedAt = now
		lockExpiresAt = now.Add(time.Duration(r.lockMinutes()) * time.Minute)
	}
	result, err := tx.ExecContext(ctx, `
		INSERT INTO tickets (
			ticket_number, reporter_name, reporter_department, reporter_floor, location,
			title, description, category_id, department_id, priority_id, status_id, pic_id,
			locked_at, lock_expires_at, created_by_name, created_by_type, updated_by_name,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Superadmin', ?, ?, ?)`,
		ticketNumber, input.ReporterName, input.ReporterDepartment,
		nullableString(input.ReporterFloor), nullableString(input.Location),
		input.Title, input.Description, categoryID,
		nullableIntPointer(input.DepartmentID), nullableIntPointer(input.PriorityID),
		statusID, nullableIntPointer(input.PICID), lockedAt, lockExpiresAt,
		input.ActorName, input.ActorName, now, now,
	)
	if err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("insert admin ticket: %w", err)
	}
	ticketID, err := result.LastInsertId()
	if err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("get created admin ticket ID: %w", err)
	}

	historyMessage := fmt.Sprintf(
		"Tiket dibuat oleh %s (%s) atas nama %s",
		input.ActorType, input.ActorName, input.ReporterName,
	)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_histories (
			ticket_id, actor_name, actor_type, action, field_changed,
			old_value, new_value, created_at
		) VALUES (?, ?, ?, 'ticket_created', 'created', NULL, ?, ?)`,
		ticketID, input.ActorName, input.ActorType, historyMessage, now,
	); err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("insert admin ticket creation history: %w", err)
	}

	if err := insertTicketActivityLog(
		ctx, tx, &input.ActorID, "ticket_created", ticketID,
		fmt.Sprintf("Tiket %s dicatat oleh %s atas nama %s", ticketNumber, input.ActorName, input.ReporterName),
		nil,
		map[string]any{
			"ticket_number": ticketNumber,
			"title":         input.Title,
			"category_id":   categoryID,
			"department_id": nullableIntPointer(input.DepartmentID),
			"status_id":     statusID,
			"priority_id":   nullableIntPointer(input.PriorityID),
		},
		input.IPAddress, input.UserAgent, now,
	); err != nil {
		return AdminTicketCreateResult{}, err
	}

	notifiableUserIDs, err := insertNewTicketNotifications(ctx, tx, ticketID, ticketNumber, input.Title, input.ReporterName, now)
	if err != nil {
		return AdminTicketCreateResult{}, err
	}
	var unreadCount int64
	if len(notifiableUserIDs) > 0 {
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM notifications
			WHERE notifiable_type = ? AND notifiable_id = ? AND read_at IS NULL`,
			userModelType, notifiableUserIDs[0],
		).Scan(&unreadCount); err != nil {
			return AdminTicketCreateResult{}, fmt.Errorf("count unread ticket notifications: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return AdminTicketCreateResult{}, fmt.Errorf("commit admin ticket creation: %w", err)
	}
	return AdminTicketCreateResult{
		ID:                ticketID,
		TicketNumber:      ticketNumber,
		Title:             input.Title,
		ReporterName:      input.ReporterName,
		NotifiableUserIDs: notifiableUserIDs,
		UnreadCount:       unreadCount,
	}, nil
}

func validateOptionalAdminTicketRelation(ctx context.Context, tx *sql.Tx, table string, id *int64) error {
	if id == nil {
		return nil
	}
	switch table {
	case "departemen", "priorities", "users":
	default:
		return fmt.Errorf("unsupported admin ticket relation %q", table)
	}
	var exists int
	query := "SELECT 1 FROM " + table + " WHERE id = ? LIMIT 1"
	if err := tx.QueryRowContext(ctx, query, *id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s not found", table)
		}
		return err
	}
	return nil
}

func insertNewTicketNotifications(
	ctx context.Context,
	tx *sql.Tx,
	ticketID int64,
	ticketNumber, title, reporterName string,
	createdAt time.Time,
) ([]int64, error) {
	recipientIDs, err := ticketNotificationRecipientIDs(ctx, tx)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(map[string]any{
		"ticket_id":     ticketID,
		"ticket_number": ticketNumber,
		"title":         title,
		"reporter_name": reporterName,
		"action":        "new_ticket",
		"message":       fmt.Sprintf("Tiket baru %s dari %s: %s", ticketNumber, reporterName, title),
		"url":           fmt.Sprintf("/admin/tiket/%d", ticketID),
	})
	if err != nil {
		return nil, fmt.Errorf("encode new ticket notification: %w", err)
	}

	for _, userID := range recipientIDs {
		notificationID, err := randomUUID()
		if err != nil {
			return nil, fmt.Errorf("generate ticket notification ID: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO notifications (
				id, type, notifiable_type, notifiable_id, data, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			notificationID, `App\Notifications\NewTicketNotification`,
			userModelType, userID, string(data), createdAt, createdAt,
		); err != nil {
			return nil, fmt.Errorf("insert new ticket notification: %w", err)
		}
	}
	return recipientIDs, nil
}

func ticketNotificationRecipientIDs(ctx context.Context, tx *sql.Tx) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT users.id
		FROM users
		JOIN model_has_roles ON model_has_roles.model_id = users.id
			AND model_has_roles.model_type = ?
		JOIN roles ON roles.id = model_has_roles.role_id
		WHERE roles.guard_name = 'web' AND roles.name IN ('Superadmin', 'IT Staff')
		ORDER BY users.id`, userModelType)
	if err != nil {
		return nil, fmt.Errorf("query ticket notification recipients: %w", err)
	}
	defer rows.Close()

	recipientIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("scan ticket notification recipient: %w", err)
		}
		recipientIDs = append(recipientIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read ticket notification recipients: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close ticket notification recipients: %w", err)
	}
	return recipientIDs, nil
}

func randomUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(value[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:]), nil
}

func nullableIntPointer(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}
