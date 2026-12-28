package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

type MasterDataValidationError struct {
	Errors map[string]string
}

func (e *MasterDataValidationError) Error() string {
	return "invalid master data"
}

type AppearanceColors struct {
	Status       map[string]string `json:"status"`
	Priority     map[string]string `json:"priority"`
	StatusByID   map[int64]string  `json:"status_by_id"`
	PriorityByID map[int64]string  `json:"priority_by_id"`
}

type AdminMasterDataInput struct {
	Name        string         `json:"name"`
	Description OptionalString `json:"description"`
	Code        OptionalString `json:"code"`
	Level       *int           `json:"level"`
	Order       *int           `json:"order"`
	ColorToken  OptionalString `json:"color_token"`
	ColorHex    OptionalString `json:"color_hex"`
	IsActive    *bool          `json:"is_active"`
	ActorID     int64          `json:"actor_id"`
	ActorName   string         `json:"actor_name"`
	IPAddress   string         `json:"ip_address"`
	UserAgent   string         `json:"user_agent"`
}

type OptionalString struct {
	Value   *string
	Present bool
}

func (s *OptionalString) UnmarshalJSON(data []byte) error {
	s.Present = true
	if string(data) == "null" {
		s.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	s.Value = &value
	return nil
}

type AdminMasterCategory struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	TicketsCount int64     `json:"tickets_count"`
}

type AdminMasterPriority struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Level        int       `json:"level"`
	ColorToken   string    `json:"color_token"`
	ColorHex     *string   `json:"color_hex"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	TicketsCount int64     `json:"tickets_count"`
}

type AdminMasterStatus struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	SystemKey    *string   `json:"system_key"`
	Order        int       `json:"order"`
	ColorToken   string    `json:"color_token"`
	ColorHex     *string   `json:"color_hex"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	TicketsCount int64     `json:"tickets_count"`
}

type AdminMasterDepartment struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Code         *string   `json:"code"`
	Description  *string   `json:"description"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	TicketsCount int64     `json:"tickets_count"`
}

type AdminMasterDataDeleteResult struct {
	Name        string
	TicketCount int64
}

func IsAdminMasterDataResource(resource string) bool {
	switch resource {
	case "categories", "priorities", "statuses", "departments":
		return true
	default:
		return false
	}
}

var adminMasterColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func ValidateAdminMasterData(resource string, input AdminMasterDataInput, update bool) map[string]string {
	errs := make(map[string]string)
	for field, message := range ValidateAdminMasterActor(input) {
		errs[field] = message
	}
	maxName := 100
	if resource == "priorities" || resource == "statuses" {
		maxName = 50
	}
	if strings.TrimSpace(input.Name) == "" || len([]rune(input.Name)) > maxName {
		errs["name"] = "Nama wajib diisi dan tidak boleh melebihi batas karakter."
	}
	validateOptionalText := func(field string, value OptionalString, max int) {
		if value.Value != nil && len([]rune(*value.Value)) > max {
			errs[field] = "Isian terlalu panjang."
		}
	}
	switch resource {
	case "categories":
		validateOptionalText("description", input.Description, 500)
	case "departments":
		validateOptionalText("code", input.Code, 20)
		validateOptionalText("description", input.Description, 500)
	case "priorities":
		if !update && input.Level == nil {
			errs["level"] = "Level prioritas wajib diisi."
		} else if input.Level != nil && (*input.Level < 1 || *input.Level > 10) {
			errs["level"] = "Level prioritas harus antara 1 dan 10."
		}
		validateOptionalText("color_token", input.ColorToken, 30)
		if value := optionalColorValue(input.ColorHex); value != nil && !adminMasterColorPattern.MatchString(*value) {
			errs["color_hex"] = "Warna harus menggunakan format HEX #RRGGBB."
		}
	case "statuses":
		if !update && input.Order == nil {
			errs["order"] = "Urutan status wajib diisi."
		} else if input.Order != nil && (*input.Order < 1 || *input.Order > 100) {
			errs["order"] = "Urutan status harus antara 1 dan 100."
		}
		if value := optionalColorValue(input.ColorHex); value != nil && !adminMasterColorPattern.MatchString(*value) {
			errs["color_hex"] = "Warna harus menggunakan format HEX #RRGGBB."
		}
	default:
		errs["resource"] = "Jenis data master tidak valid."
	}
	if update && input.IsActive == nil {
		errs["is_active"] = "Status aktif wajib ditentukan."
	}
	return errs
}

func ValidateAdminMasterActor(input AdminMasterDataInput) map[string]string {
	errs := make(map[string]string)
	if input.ActorID < 1 || strings.TrimSpace(input.ActorName) == "" || len([]rune(input.ActorName)) > 100 {
		errs["actor_id"] = "Pengguna yang mengelola data master tidak valid."
	}
	if len(input.IPAddress) > 45 {
		errs["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		errs["user_agent"] = "Informasi browser terlalu panjang."
	}
	return errs
}

func (r *TicketRepository) ListAdminMasterData(ctx context.Context, resource string) (any, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("ticket database is not configured")
	}
	switch resource {
	case "categories":
		return r.listAdminCategories(ctx)
	case "priorities":
		return r.listAdminPriorities(ctx)
	case "statuses":
		return r.listAdminStatuses(ctx)
	case "departments":
		return r.listAdminDepartments(ctx)
	default:
		return nil, fmt.Errorf("unsupported admin master data resource")
	}
}

func (r *TicketRepository) listAdminCategories(ctx context.Context) ([]AdminMasterCategory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.description, c.is_active, c.created_at, c.updated_at, COUNT(t.id)
		FROM categories AS c
		LEFT JOIN tickets AS t ON t.category_id = c.id
		GROUP BY c.id, c.name, c.description, c.is_active, c.created_at, c.updated_at
		ORDER BY c.name`)
	if err != nil {
		return nil, fmt.Errorf("query admin categories: %w", err)
	}
	defer rows.Close()
	items := make([]AdminMasterCategory, 0)
	for rows.Next() {
		var item AdminMasterCategory
		var description sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &description, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.TicketsCount); err != nil {
			return nil, fmt.Errorf("scan admin category: %w", err)
		}
		item.Description = nullStringPointer(description)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin categories: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) listAdminPriorities(ctx context.Context) ([]AdminMasterPriority, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.name, p.level, p.color_token, p.color_hex, p.is_active, p.created_at, p.updated_at, COUNT(t.id)
		FROM priorities AS p
		LEFT JOIN tickets AS t ON t.priority_id = p.id
		GROUP BY p.id, p.name, p.level, p.color_token, p.color_hex, p.is_active, p.created_at, p.updated_at
		ORDER BY p.level`)
	if err != nil {
		return nil, fmt.Errorf("query admin priorities: %w", err)
	}
	defer rows.Close()
	items := make([]AdminMasterPriority, 0)
	for rows.Next() {
		var item AdminMasterPriority
		var colorHex sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &item.Level, &item.ColorToken, &colorHex, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.TicketsCount); err != nil {
			return nil, fmt.Errorf("scan admin priority: %w", err)
		}
		item.ColorHex = nullStringPointer(colorHex)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin priorities: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) listAdminStatuses(ctx context.Context) ([]AdminMasterStatus, error) {
	query := "SELECT s.id, s.name, s.system_key, s.`order`, s.color_token, s.color_hex, s.is_active, s.created_at, s.updated_at, COUNT(t.id) " +
		"FROM statuses AS s " +
		"LEFT JOIN tickets AS t ON t.status_id = s.id " +
		"GROUP BY s.id, s.name, s.system_key, s.`order`, s.color_token, s.color_hex, s.is_active, s.created_at, s.updated_at " +
		"ORDER BY s.`order`"
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query admin statuses: %w", err)
	}
	defer rows.Close()
	items := make([]AdminMasterStatus, 0)
	for rows.Next() {
		var item AdminMasterStatus
		var systemKey, colorHex sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &systemKey, &item.Order, &item.ColorToken, &colorHex, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.TicketsCount); err != nil {
			return nil, fmt.Errorf("scan admin status: %w", err)
		}
		item.SystemKey = nullStringPointer(systemKey)
		item.ColorHex = nullStringPointer(colorHex)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin statuses: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) listAdminDepartments(ctx context.Context) ([]AdminMasterDepartment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT d.id, d.name, d.code, d.description, d.is_active, d.created_at, d.updated_at, COUNT(t.id)
		FROM departemen AS d
		LEFT JOIN tickets AS t ON t.department_id = d.id
		GROUP BY d.id, d.name, d.code, d.description, d.is_active, d.created_at, d.updated_at
		ORDER BY d.name`)
	if err != nil {
		return nil, fmt.Errorf("query admin departments: %w", err)
	}
	defer rows.Close()
	items := make([]AdminMasterDepartment, 0)
	for rows.Next() {
		var item AdminMasterDepartment
		var code, description sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &code, &description, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.TicketsCount); err != nil {
			return nil, fmt.Errorf("scan admin department: %w", err)
		}
		item.Code = nullStringPointer(code)
		item.Description = nullStringPointer(description)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin departments: %w", err)
	}
	return items, nil
}

func (r *TicketRepository) CreateAdminMasterData(
	ctx context.Context,
	resource string,
	input AdminMasterDataInput,
) (int64, error) {
	if r == nil || r.db == nil {
		return 0, fmt.Errorf("ticket database is not configured")
	}
	var query string
	var args []any
	now := time.Now()
	switch resource {
	case "categories":
		query = "INSERT INTO categories (name, description, is_active, created_at, updated_at) VALUES (?, ?, 1, ?, ?)"
		args = []any{input.Name, optionalStringValue(input.Description), now, now}
	case "departments":
		query = "INSERT INTO departemen (name, code, description, is_active, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?)"
		args = []any{input.Name, optionalStringValue(input.Code), optionalStringValue(input.Description), now, now}
	case "priorities":
		if input.Level == nil {
			return 0, fmt.Errorf("priority level is required")
		}
		colorToken := optionalStringValue(input.ColorToken)
		if colorToken == nil {
			defaultToken := "neutral"
			colorToken = &defaultToken
		}
		colorHex := optionalStringValue(input.ColorHex)
		if colorHex == nil || *colorHex == "" {
			defaultHex := priorityDefaultColor(input.Name, *input.Level)
			colorHex = &defaultHex
		}
		query = "INSERT INTO priorities (name, level, color_token, color_hex, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, 1, ?, ?)"
		args = []any{input.Name, *input.Level, colorToken, strings.ToUpper(*colorHex), now, now}
	case "statuses":
		if input.Order == nil {
			return 0, fmt.Errorf("status order is required")
		}
		colorHex := optionalStringValue(input.ColorHex)
		if colorHex == nil || *colorHex == "" {
			defaultHex := "#64748B"
			colorHex = &defaultHex
		}
		query = "INSERT INTO statuses (name, system_key, `order`, color_token, color_hex, is_active, created_at, updated_at) VALUES (?, NULL, ?, 'neutral', ?, ?, ?, ?)"
		isActive := true
		if input.IsActive != nil {
			isActive = *input.IsActive
		}
		args = []any{input.Name, *input.Order, strings.ToUpper(*colorHex), isActive, now, now}
	default:
		return 0, fmt.Errorf("unsupported admin master data resource")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin admin master data creation: %w", err)
	}
	defer tx.Rollback()

	if validationErr := validateMasterDataUniqueness(ctx, tx, resource, input, 0); validationErr != nil {
		return 0, validationErr
	}

	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		if validationErr := mapMasterDataDuplicateError(resource, err); validationErr != nil {
			return 0, validationErr
		}
		return 0, fmt.Errorf("create admin master data: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read created admin master data ID: %w", err)
	}
	action, subjectType, label := adminMasterAudit(resource)
	if err := insertMasterDataActivityLog(
		ctx, tx, input, action+"_created", subjectType, id,
		fmt.Sprintf("%s %s dibuat oleh %s", label, input.Name, input.ActorName),
		nil, map[string]any{"name": input.Name}, now,
	); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit admin master data creation: %w", err)
	}
	return id, nil
}

func (r *TicketRepository) UpdateAdminMasterData(
	ctx context.Context,
	resource string,
	id int64,
	input AdminMasterDataInput,
) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("ticket database is not configured")
	}
	table, _, err := adminMasterDataTable(resource)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin admin master data update: %w", err)
	}
	defer tx.Rollback()

	var existingID int64
	var currentName sql.NullString
	var currentActive bool
	if err := tx.QueryRowContext(ctx, "SELECT id, name, is_active FROM "+table+" WHERE id = ? FOR UPDATE", id).Scan(&existingID, &currentName, &currentActive); err != nil {
		return fmt.Errorf("find admin master data for update: %w", err)
	}

	if validationErr := validateMasterDataUniqueness(ctx, tx, resource, input, id); validationErr != nil {
		return validationErr
	}

	now := time.Now()
	var query string
	var args []any
	name := input.Name
	if name == "" {
		name = currentName.String
	}
	isActive := currentActive
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	switch resource {
	case "categories":
		query = "UPDATE categories SET name = ?, is_active = ?, updated_at = ?"
		args = []any{name, isActive, now}
		if input.Description.Present {
			query += ", description = ?"
			args = append(args, optionalStringValue(input.Description))
		}
	case "departments":
		query = "UPDATE departemen SET name = ?, is_active = ?, updated_at = ?"
		args = []any{name, isActive, now}
		if input.Code.Present {
			query += ", code = ?"
			args = append(args, optionalStringValue(input.Code))
		}
		if input.Description.Present {
			query += ", description = ?"
			args = append(args, optionalStringValue(input.Description))
		}
	case "priorities":
		var currentLevel int
		var currentColorHex sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT level, color_hex FROM priorities WHERE id = ?", id).Scan(&currentLevel, &currentColorHex); err != nil {
			return fmt.Errorf("read current admin priority values: %w", err)
		}
		level := currentLevel
		if input.Level != nil {
			level = *input.Level
		}
		query = "UPDATE priorities SET name = ?, level = ?, is_active = ?, updated_at = ?"
		args = []any{name, level, isActive, now}
		if input.ColorToken.Present {
			query += ", color_token = ?"
			args = append(args, optionalStringValue(input.ColorToken))
		}
		if colorHex := optionalColorValue(input.ColorHex); colorHex != nil {
			query += ", color_hex = ?"
			args = append(args, strings.ToUpper(*colorHex))
		}
	case "statuses":
		var currentOrder int
		var currentColorHex sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT `order`, color_hex FROM statuses WHERE id = ?", id).Scan(&currentOrder, &currentColorHex); err != nil {
			return fmt.Errorf("read current admin status values: %w", err)
		}
		order := currentOrder
		if input.Order != nil {
			order = *input.Order
		}
		query = "UPDATE statuses SET name = ?, `order` = ?, is_active = ?, updated_at = ?"
		args = []any{name, order, isActive, now}
		if colorHex := optionalColorValue(input.ColorHex); colorHex != nil {
			query += ", color_hex = ?"
			args = append(args, strings.ToUpper(*colorHex))
		}
	default:
		return fmt.Errorf("unsupported admin master data resource")
	}
	query += " WHERE id = ?"
	args = append(args, id)
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		if validationErr := mapMasterDataDuplicateError(resource, err); validationErr != nil {
			return validationErr
		}
		return fmt.Errorf("update admin master data: %w", err)
	}
	action, subjectType, label := adminMasterAudit(resource)
	if err := insertMasterDataActivityLog(
		ctx, tx, input, action+"_updated", subjectType, id,
		fmt.Sprintf("%s %s diperbarui oleh %s", label, name, input.ActorName),
		map[string]any{"name": currentName.String},
		map[string]any{"name": name},
		now,
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit admin master data update: %w", err)
	}
	return nil
}

func (r *TicketRepository) DeleteAdminMasterData(ctx context.Context, resource string, id int64, input AdminMasterDataInput) (AdminMasterDataDeleteResult, error) {
	if r == nil || r.db == nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("ticket database is not configured")
	}
	table, ticketColumn, err := adminMasterDataTable(resource)
	if err != nil {
		return AdminMasterDataDeleteResult{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("begin admin master data deletion: %w", err)
	}
	defer tx.Rollback()

	var result AdminMasterDataDeleteResult
	if err := tx.QueryRowContext(ctx, "SELECT name FROM "+table+" WHERE id = ? FOR UPDATE", id).Scan(&result.Name); err != nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("find admin master data for deletion: %w", err)
	}
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM tickets WHERE "+ticketColumn+" = ?", id).Scan(&result.TicketCount); err != nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("count tickets using admin master data: %w", err)
	}
	if result.TicketCount > 0 {
		return result, nil
	}
	action, subjectType, label := adminMasterAudit(resource)
	if err := insertMasterDataActivityLog(
		ctx, tx, input, action+"_deleted", subjectType, id,
		fmt.Sprintf("%s %s dihapus oleh %s", label, result.Name, input.ActorName),
		map[string]any{"name": result.Name}, nil, time.Now(),
	); err != nil {
		return AdminMasterDataDeleteResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE id = ?", id); err != nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("delete admin master data: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return AdminMasterDataDeleteResult{}, fmt.Errorf("commit admin master data deletion: %w", err)
	}
	return result, nil
}

func adminMasterDataTable(resource string) (string, string, error) {
	switch resource {
	case "categories":
		return "categories", "category_id", nil
	case "priorities":
		return "priorities", "priority_id", nil
	case "statuses":
		return "statuses", "status_id", nil
	case "departments":
		return "departemen", "department_id", nil
	default:
		return "", "", fmt.Errorf("unsupported admin master data resource")
	}
}

func adminMasterAudit(resource string) (string, string, string) {
	switch resource {
	case "categories":
		return "category", "App\\Models\\Category", "Kategori"
	case "priorities":
		return "priority", "App\\Models\\Priority", "Prioritas"
	case "statuses":
		return "status", "App\\Models\\Status", "Status"
	case "departments":
		return "department", "App\\Models\\Department", "Departemen"
	default:
		return "", "", ""
	}
}

func insertMasterDataActivityLog(
	ctx context.Context,
	tx *sql.Tx,
	input AdminMasterDataInput,
	action, subjectType string,
	subjectID int64,
	description string,
	oldValues, newValues map[string]any,
	createdAt time.Time,
) error {
	var oldJSON, newJSON any
	if oldValues != nil {
		encoded, err := json.Marshal(oldValues)
		if err != nil {
			return fmt.Errorf("encode old master data activity values: %w", err)
		}
		oldJSON = string(encoded)
	}
	if newValues != nil {
		encoded, err := json.Marshal(newValues)
		if err != nil {
			return fmt.Errorf("encode new master data activity values: %w", err)
		}
		newJSON = string(encoded)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO activity_logs (
			user_id, action, subject_type, subject_id, description,
			old_values, new_values, ip_address, user_agent, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		input.ActorID, action, subjectType, subjectID, description, oldJSON, newJSON,
		nullableText(input.IPAddress), nullableText(input.UserAgent), createdAt, createdAt,
	); err != nil {
		return fmt.Errorf("insert master data activity log: %w", err)
	}
	return nil
}

func nullStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func optionalStringValue(value OptionalString) *string {
	if !value.Present || value.Value == nil {
		return nil
	}
	if *value.Value == "" {
		return nil
	}
	return value.Value
}

func optionalColorValue(value OptionalString) *string {
	color := optionalStringValue(value)
	if color == nil || strings.TrimSpace(*color) == "" {
		return nil
	}
	return color
}

func validateMasterDataUniqueness(
	ctx context.Context,
	tx *sql.Tx,
	resource string,
	input AdminMasterDataInput,
	excludeID int64,
) error {
	table, _, err := adminMasterDataTable(resource)
	if err != nil {
		return err
	}
	errs := make(map[string]string)

	name := strings.TrimSpace(input.Name)
	if name != "" {
		exists, err := masterValueExists(ctx, tx, table, "name", name, excludeID)
		if err != nil {
			return err
		}
		if exists {
			errs["name"] = masterDuplicateMessage(resource, "name")
		}
	}

	switch resource {
	case "priorities":
		if input.Level != nil {
			exists, err := masterValueExists(ctx, tx, table, "level", *input.Level, excludeID)
			if err != nil {
				return err
			}
			if exists {
				errs["level"] = "Level prioritas sudah digunakan."
			}
		}
	case "statuses":
		if input.Order != nil {
			exists, err := masterValueExists(ctx, tx, table, "`order`", *input.Order, excludeID)
			if err != nil {
				return err
			}
			if exists {
				errs["order"] = "Urutan status sudah digunakan."
			}
		}
	case "departments":
		if code := optionalStringValue(input.Code); code != nil && strings.TrimSpace(*code) != "" {
			exists, err := masterValueExists(ctx, tx, table, "code", strings.TrimSpace(*code), excludeID)
			if err != nil {
				return err
			}
			if exists {
				errs["code"] = "Kode departemen sudah digunakan."
			}
		}
	}

	if len(errs) > 0 {
		return &MasterDataValidationError{Errors: errs}
	}
	return nil
}

func masterValueExists(ctx context.Context, tx *sql.Tx, table, column string, value any, excludeID int64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM " + table + " WHERE " + column + " = ?"
	args := []any{value}
	if excludeID > 0 {
		query += " AND id <> ?"
		args = append(args, excludeID)
	}
	query += ")"
	var exists bool
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&exists); err != nil {
		return false, fmt.Errorf("check master data uniqueness on %s.%s: %w", table, column, err)
	}
	return exists, nil
}

func mapMasterDataDuplicateError(resource string, err error) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		return nil
	}
	msg := strings.ToLower(mysqlErr.Message)
	switch {
	case strings.Contains(msg, "level"):
		return &MasterDataValidationError{Errors: map[string]string{"level": "Level prioritas sudah digunakan."}}
	case strings.Contains(msg, "order"):
		return &MasterDataValidationError{Errors: map[string]string{"order": "Urutan status sudah digunakan."}}
	case strings.Contains(msg, "code"):
		return &MasterDataValidationError{Errors: map[string]string{"code": "Kode departemen sudah digunakan."}}
	default:
		return &MasterDataValidationError{Errors: map[string]string{"name": masterDuplicateMessage(resource, "name")}}
	}
}

func masterDuplicateMessage(resource, field string) string {
	if field == "name" {
		switch resource {
		case "categories":
			return "Nama kategori sudah terdaftar."
		case "priorities":
			return "Nama prioritas sudah terdaftar."
		case "statuses":
			return "Nama status sudah terdaftar."
		case "departments":
			return "Nama departemen sudah terdaftar."
		}
	}
	return "Nilai sudah digunakan."
}

func (r *TicketRepository) GetAppearanceColors(ctx context.Context) (AppearanceColors, error) {
	if r == nil || r.db == nil {
		return AppearanceColors{}, fmt.Errorf("ticket database is not configured")
	}

	colors := AppearanceColors{
		Status:       make(map[string]string),
		Priority:     make(map[string]string),
		StatusByID:   make(map[int64]string),
		PriorityByID: make(map[int64]string),
	}

	statusRows, err := r.db.QueryContext(ctx, "SELECT id, name, system_key, color_hex FROM statuses ORDER BY `order`")
	if err != nil {
		return AppearanceColors{}, fmt.Errorf("query status colors: %w", err)
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var id int64
		var name string
		var systemKey, colorHex sql.NullString
		if err := statusRows.Scan(&id, &name, &systemKey, &colorHex); err != nil {
			return AppearanceColors{}, fmt.Errorf("scan status color: %w", err)
		}
		resolved := resolveStatusColorHex(name, systemKey.String, colorHex.String)
		colors.Status[name] = resolved
		colors.StatusByID[id] = resolved
	}
	if err := statusRows.Err(); err != nil {
		return AppearanceColors{}, fmt.Errorf("iterate status colors: %w", err)
	}

	priorityRows, err := r.db.QueryContext(ctx, "SELECT id, name, level, color_hex FROM priorities ORDER BY level")
	if err != nil {
		return AppearanceColors{}, fmt.Errorf("query priority colors: %w", err)
	}
	defer priorityRows.Close()
	for priorityRows.Next() {
		var id int64
		var name string
		var level int
		var colorHex sql.NullString
		if err := priorityRows.Scan(&id, &name, &level, &colorHex); err != nil {
			return AppearanceColors{}, fmt.Errorf("scan priority color: %w", err)
		}
		resolved := resolvePriorityColorHex(name, level, colorHex.String)
		colors.Priority[name] = resolved
		colors.PriorityByID[id] = resolved
	}
	if err := priorityRows.Err(); err != nil {
		return AppearanceColors{}, fmt.Errorf("iterate priority colors: %w", err)
	}

	return colors, nil
}

func resolveStatusColorHex(name, systemKey, colorHex string) string {
	if strings.TrimSpace(colorHex) != "" {
		return colorHex
	}
	switch name {
	case "Open":
		return "#2563EB"
	case "In Progress":
		return "#F59E0B"
	case "Waiting":
		return "#7C3AED"
	case "Resolved":
		return "#16A34A"
	}
	switch systemKey {
	case "open":
		return "#2563EB"
	case "in_progress":
		return "#F59E0B"
	case "waiting":
		return "#7C3AED"
	case "resolved":
		return "#16A34A"
	default:
		return "#64748B"
	}
}

func resolvePriorityColorHex(name string, level int, colorHex string) string {
	if strings.TrimSpace(colorHex) != "" {
		return colorHex
	}
	return priorityDefaultColor(name, level)
}
