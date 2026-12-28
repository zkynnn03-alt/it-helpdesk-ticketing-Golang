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
	ErrCategoryUnavailable = errors.New("ticket category is unavailable")
	ErrNoTicketStatus      = errors.New("no ticket status is available")
)

type Category struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type CreateGuestTicketInput struct {
	ReporterName       string `json:"reporter_name"`
	ReporterDepartment string `json:"reporter_department"`
	ReporterFloor      string `json:"reporter_floor"`
	Location           string `json:"location"`
	CategoryID         int64  `json:"category_id"`
	Description        string `json:"description"`
	IPAddress          string `json:"ip_address"`
	UserAgent          string `json:"user_agent"`
}

type TicketReceipt struct {
	ID                int64     `json:"id"`
	TicketNumber      string    `json:"ticket_number"`
	Title             string    `json:"title"`
	ReporterName      string    `json:"reporter_name"`
	CreatedAt         time.Time `json:"created_at"`
	NotifiableUserIDs []int64   `json:"notifiable_user_ids"`
	UnreadCount       int64     `json:"unread_count"`
}

type TicketSuccessReceipt struct {
	TicketNumber string    `json:"ticket_number"`
	Title        string    `json:"title"`
	ReporterName string    `json:"reporter_name"`
	CreatedAt    time.Time `json:"created_at"`
}

type PublicTicketSearchItem struct {
	ID           int64               `json:"id"`
	TicketNumber string              `json:"ticket_number"`
	Title        string              `json:"title"`
	CreatedAt    time.Time           `json:"created_at"`
	Status       PublicStatusSummary `json:"status"`
}

type PublicStatusSummary struct {
	Name       string `json:"name"`
	ColorToken string `json:"color_token"`
}

type PublicTicketSearch struct {
	Data     []PublicTicketSearchItem `json:"data"`
	Total    int64                    `json:"total"`
	From     *int                     `json:"from"`
	To       *int                     `json:"to"`
	Page     int                      `json:"-"`
	LastPage int                      `json:"-"`
}

var reporterDepartments = map[string]struct{}{
	"TRL":       {},
	"TKDN":      {},
	"Invoicing": {},
	"Admin":     {},
	"Marketing": {},
	"Inspector": {},
	"HSE":       {},
	"Manager":   {},
}

func ValidateGuestTicket(input *CreateGuestTicketInput) map[string]string {
	input.ReporterName = strings.TrimSpace(input.ReporterName)
	input.ReporterDepartment = strings.TrimSpace(input.ReporterDepartment)
	input.ReporterFloor = strings.TrimSpace(input.ReporterFloor)
	input.Location = strings.TrimSpace(input.Location)
	input.Description = strings.TrimSpace(input.Description)

	errs := make(map[string]string)
	if input.ReporterName == "" {
		errs["reporter_name"] = "Nama pelapor wajib diisi."
	} else if utf8.RuneCountInString(input.ReporterName) > 100 {
		errs["reporter_name"] = "Nama pelapor tidak boleh lebih dari 100 karakter."
	}

	if input.ReporterDepartment == "" {
		errs["reporter_department"] = "Departemen/bagian pelapor wajib diisi."
	} else if _, ok := reporterDepartments[input.ReporterDepartment]; !ok {
		errs["reporter_department"] = "Pilih departemen/bagian dari daftar yang tersedia."
	}

	if utf8.RuneCountInString(input.ReporterFloor) > 50 {
		errs["reporter_floor"] = "Lantai tidak boleh lebih dari 50 karakter."
	}
	if utf8.RuneCountInString(input.Location) > 100 {
		errs["location"] = "Lokasi tidak boleh lebih dari 100 karakter."
	}
	descriptionLength := utf8.RuneCountInString(input.Description)
	if descriptionLength < 10 {
		errs["description"] = "Ringkasan kendala minimal 10 karakter untuk kejelasan penanganan."
	} else if descriptionLength > 5000 {
		errs["description"] = "Ringkasan kendala tidak boleh lebih dari 5000 karakter."
	}
	if input.CategoryID < 1 {
		errs["category_id"] = "Pilih salah satu kategori kendala."
	}
	if len(input.IPAddress) > 45 {
		errs["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		errs["user_agent"] = "Informasi browser terlalu panjang."
	}
	return errs
}

func (r *TicketRepository) GetActiveCategories(ctx context.Context) ([]Category, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("ticket database is not configured")
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description
		FROM categories
		WHERE is_active = 1
		ORDER BY CASE WHEN name = 'OTHER' THEN 1 ELSE 0 END, name`)
	if err != nil {
		return nil, fmt.Errorf("query active categories: %w", err)
	}
	defer rows.Close()

	categories := make([]Category, 0)
	for rows.Next() {
		var category Category
		var description sql.NullString
		if err := rows.Scan(&category.ID, &category.Name, &description); err != nil {
			return nil, fmt.Errorf("scan active category: %w", err)
		}
		if description.Valid {
			category.Description = &description.String
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read active categories: %w", err)
	}
	return categories, nil
}

func (r *TicketRepository) SearchPublicTickets(ctx context.Context, reporterName string, page, perPage int) (PublicTicketSearch, error) {
	if r == nil || r.db == nil {
		return PublicTicketSearch{}, fmt.Errorf("ticket database is not configured")
	}

	searchPattern := "%" + reporterName + "%"
	var total int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM tickets
		WHERE reporter_name LIKE ?`, searchPattern).Scan(&total); err != nil {
		return PublicTicketSearch{}, fmt.Errorf("count tickets by reporter: %w", err)
	}

	result := PublicTicketSearch{
		Data:     make([]PublicTicketSearchItem, 0),
		Total:    total,
		Page:     page,
		LastPage: 1,
	}
	if total > 0 {
		result.LastPage = int((total + int64(perPage) - 1) / int64(perPage))
		offset := (page - 1) * perPage
		if offset < int(total) {
			from := offset + 1
			to := offset + perPage
			if to > int(total) {
				to = int(total)
			}
			result.From = &from
			result.To = &to
		}
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.ticket_number, t.title, t.created_at, s.name, s.color_token
		FROM tickets AS t
		JOIN statuses AS s ON s.id = t.status_id
		WHERE t.reporter_name LIKE ?
		ORDER BY t.id DESC
		LIMIT ? OFFSET ?`, searchPattern, perPage, (page-1)*perPage)
	if err != nil {
		return PublicTicketSearch{}, fmt.Errorf("query tickets by reporter: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item PublicTicketSearchItem
		if err := rows.Scan(
			&item.ID,
			&item.TicketNumber,
			&item.Title,
			&item.CreatedAt,
			&item.Status.Name,
			&item.Status.ColorToken,
		); err != nil {
			return PublicTicketSearch{}, fmt.Errorf("scan ticket search result: %w", err)
		}
		result.Data = append(result.Data, item)
	}
	if err := rows.Err(); err != nil {
		return PublicTicketSearch{}, fmt.Errorf("read ticket search results: %w", err)
	}

	return result, nil
}

func (r *TicketRepository) CreateGuestTicket(ctx context.Context, input CreateGuestTicketInput) (TicketReceipt, error) {
	if r == nil || r.db == nil {
		return TicketReceipt{}, fmt.Errorf("ticket database is not configured")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketReceipt{}, fmt.Errorf("begin ticket transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// Match the row lock used by Laravel's ticket-number generator so both
	// applications serialize number allocation while writing to this database.
	var allocatorID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM statuses ORDER BY id LIMIT 1 FOR UPDATE`).Scan(&allocatorID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TicketReceipt{}, ErrNoTicketStatus
		}
		return TicketReceipt{}, fmt.Errorf("lock ticket number allocator: %w", err)
	}

	var categoryID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM categories
		WHERE id = ? AND is_active = 1
		FOR UPDATE`, input.CategoryID).Scan(&categoryID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TicketReceipt{}, ErrCategoryUnavailable
		}
		return TicketReceipt{}, fmt.Errorf("validate ticket category: %w", err)
	}

	statusID, statusName, err := defaultTicketStatus(ctx, tx)
	if err != nil {
		return TicketReceipt{}, err
	}

	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return TicketReceipt{}, fmt.Errorf("load application timezone: %w", err)
	}
	createdAt := time.Now().In(location)
	ticketNumber, err := nextTicketNumber(ctx, tx, createdAt)
	if err != nil {
		return TicketReceipt{}, err
	}

	title := makeTicketTitle(input.Description)
	result, err := tx.ExecContext(ctx, `
		INSERT INTO tickets (
			ticket_number, reporter_name, reporter_department, reporter_floor,
			location, title, description, category_id, status_id,
			created_by_name, created_by_type, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Guest', ?, ?)`,
		ticketNumber, input.ReporterName, input.ReporterDepartment,
		nullableString(input.ReporterFloor), nullableString(input.Location),
		title, input.Description, categoryID, statusID, input.ReporterName,
		createdAt, createdAt,
	)
	if err != nil {
		return TicketReceipt{}, fmt.Errorf("insert guest ticket: %w", err)
	}
	ticketID, err := result.LastInsertId()
	if err != nil {
		return TicketReceipt{}, fmt.Errorf("get created ticket ID: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_histories (
			ticket_id, actor_name, actor_type, action, field_changed,
			old_value, new_value, created_at
		) VALUES (?, ?, 'Guest', 'ticket_created', 'status', NULL, ?, ?)`,
		ticketID, input.ReporterName, statusName, createdAt,
	); err != nil {
		return TicketReceipt{}, fmt.Errorf("insert ticket creation history: %w", err)
	}
	if err := insertTicketActivityLog(
		ctx, tx, nil, "ticket_created", ticketID,
		fmt.Sprintf("Tiket %s dibuat oleh %s", ticketNumber, input.ReporterName),
		nil,
		map[string]any{
			"ticket_number": ticketNumber,
			"title":         title,
			"category_id":   categoryID,
			"department_id": nil,
			"status_id":     statusID,
			"priority_id":   nil,
		},
		input.IPAddress, input.UserAgent, createdAt,
	); err != nil {
		return TicketReceipt{}, err
	}

	notifiableUserIDs, err := insertNewTicketNotifications(
		ctx, tx, ticketID, ticketNumber, title, input.ReporterName, createdAt,
	)
	if err != nil {
		return TicketReceipt{}, err
	}
	var unreadCount int64
	if len(notifiableUserIDs) > 0 {
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM notifications
			WHERE notifiable_type = ? AND notifiable_id = ? AND read_at IS NULL`,
			userModelType, notifiableUserIDs[0],
		).Scan(&unreadCount); err != nil {
			return TicketReceipt{}, fmt.Errorf("count unread ticket notifications: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return TicketReceipt{}, fmt.Errorf("commit ticket transaction: %w", err)
	}

	return TicketReceipt{
		ID:                ticketID,
		TicketNumber:      ticketNumber,
		Title:             title,
		ReporterName:      input.ReporterName,
		CreatedAt:         createdAt,
		NotifiableUserIDs: notifiableUserIDs,
		UnreadCount:       unreadCount,
	}, nil
}

func (r *TicketRepository) GetTicketSuccessReceipt(ctx context.Context, ticketNumber string) (TicketSuccessReceipt, error) {
	if r == nil || r.db == nil {
		return TicketSuccessReceipt{}, fmt.Errorf("ticket database is not configured")
	}
	var receipt TicketSuccessReceipt
	err := r.db.QueryRowContext(ctx, `
		SELECT ticket_number, title, reporter_name, created_at
		FROM tickets
		WHERE UPPER(ticket_number) = ?
		LIMIT 1`, ticketNumber,
	).Scan(&receipt.TicketNumber, &receipt.Title, &receipt.ReporterName, &receipt.CreatedAt)
	if err != nil {
		return TicketSuccessReceipt{}, fmt.Errorf("query ticket success receipt: %w", err)
	}
	return receipt, nil
}

func defaultTicketStatus(ctx context.Context, tx *sql.Tx) (int64, string, error) {
	queries := []string{
		`SELECT id, name FROM statuses WHERE system_key = 'open' AND is_active = 1 LIMIT 1`,
		"SELECT id, name FROM statuses WHERE is_active = 1 AND (system_key IS NULL OR system_key <> 'resolved') ORDER BY `order` LIMIT 1",
		"SELECT id, name FROM statuses WHERE is_active = 1 ORDER BY `order` LIMIT 1",
		`SELECT id, name FROM statuses WHERE system_key = 'open' LIMIT 1`,
		"SELECT id, name FROM statuses ORDER BY `order` LIMIT 1",
	}
	for _, query := range queries {
		var id int64
		var name string
		err := tx.QueryRowContext(ctx, query).Scan(&id, &name)
		if err == nil {
			return id, name, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, "", fmt.Errorf("find default ticket status: %w", err)
		}
	}
	return 0, "", ErrNoTicketStatus
}

func nextTicketNumber(ctx context.Context, tx *sql.Tx, createdAt time.Time) (string, error) {
	prefix := "TKT-" + createdAt.Format("20060102") + "-"
	var sequence int64
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(CAST(SUBSTRING_INDEX(ticket_number, '-', -1) AS UNSIGNED)), 0)
		FROM tickets
		WHERE ticket_number LIKE ?`, prefix+"%").Scan(&sequence)
	if err != nil {
		return "", fmt.Errorf("find last ticket number: %w", err)
	}
	return fmt.Sprintf("%s%04d", prefix, sequence+1), nil
}

func makeTicketTitle(description string) string {
	runes := []rune(description)
	if len(runes) <= 200 {
		return description
	}
	return string(runes[:197]) + "..."
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
