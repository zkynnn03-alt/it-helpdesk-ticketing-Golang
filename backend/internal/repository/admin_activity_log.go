package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidAdminActivityLogFilter = errors.New("invalid admin activity log filter")

type AdminActivityLogPage struct {
	Data     []AdminActivityLog     `json:"data"`
	Users    []AdminActivityLogUser `json:"users"`
	Actions  []string               `json:"actions"`
	Total    int64                  `json:"total"`
	From     *int                   `json:"from"`
	To       *int                   `json:"to"`
	Page     int                    `json:"-"`
	LastPage int                    `json:"-"`
}

type AdminActivityLog struct {
	ID          int64                 `json:"id"`
	UserID      *int64                `json:"user_id"`
	User        *AdminActivityLogUser `json:"user"`
	Action      string                `json:"action"`
	SubjectType *string               `json:"subject_type"`
	SubjectID   *int64                `json:"subject_id"`
	Description *string               `json:"description"`
	OldValues   map[string]any        `json:"old_values"`
	NewValues   map[string]any        `json:"new_values"`
	IPAddress   *string               `json:"ip_address"`
	UserAgent   *string               `json:"user_agent"`
	CreatedAt   time.Time             `json:"created_at"`
}

type AdminActivityLogUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (r *TicketRepository) ListAdminActivityLogs(
	ctx context.Context,
	filters map[string]string,
	page, perPage int,
) (AdminActivityLogPage, error) {
	if r == nil || r.db == nil {
		return AdminActivityLogPage{}, fmt.Errorf("ticket database is not configured")
	}
	if page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminActivityLogPage{}, fmt.Errorf("invalid activity log pagination")
	}

	where, args, err := buildAdminActivityLogFilters(filters)
	if err != nil {
		return AdminActivityLogPage{}, err
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM activity_logs AS a"+where, args...).Scan(&total); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("count admin activity logs: %w", err)
	}

	result := AdminActivityLogPage{
		Data:     make([]AdminActivityLog, 0),
		Users:    make([]AdminActivityLogUser, 0),
		Actions:  make([]string, 0),
		Total:    total,
		Page:     page,
		LastPage: 1,
	}
	if total > 0 {
		result.LastPage = int((total + int64(perPage) - 1) / int64(perPage))
		offset := (page - 1) * perPage
		if offset < int(total) {
			from := offset + 1
			to := min(offset+perPage, int(total))
			result.From = &from
			result.To = &to
		}
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.user_id, u.name, a.action, a.subject_type, a.subject_id,
			a.description, a.old_values, a.new_values, a.ip_address, a.user_agent, a.created_at
		FROM activity_logs AS a
		LEFT JOIN users AS u ON u.id = a.user_id`+where+`
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT ? OFFSET ?`, append(append([]any{}, args...), perPage, (page-1)*perPage)...)
	if err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("query admin activity logs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item AdminActivityLog
		var userID, subjectID sql.NullInt64
		var userName, subjectType, description, oldValues, newValues, ipAddress, userAgent sql.NullString
		if err := rows.Scan(
			&item.ID, &userID, &userName, &item.Action, &subjectType, &subjectID,
			&description, &oldValues, &newValues, &ipAddress, &userAgent, &item.CreatedAt,
		); err != nil {
			return AdminActivityLogPage{}, fmt.Errorf("scan admin activity log: %w", err)
		}
		item.UserID = nullIntPointer(userID)
		if userID.Valid && userName.Valid {
			item.User = &AdminActivityLogUser{ID: userID.Int64, Name: userName.String}
		}
		item.SubjectType = nullStringPointer(subjectType)
		item.SubjectID = nullIntPointer(subjectID)
		item.Description = nullStringPointer(description)
		item.IPAddress = nullStringPointer(ipAddress)
		item.UserAgent = nullStringPointer(userAgent)
		if item.OldValues, err = decodeActivityLogValues(oldValues); err != nil {
			return AdminActivityLogPage{}, err
		}
		if item.NewValues, err = decodeActivityLogValues(newValues); err != nil {
			return AdminActivityLogPage{}, err
		}
		result.Data = append(result.Data, item)
	}
	if err := rows.Err(); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("read admin activity logs: %w", err)
	}
	if err := rows.Close(); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("close admin activity log rows: %w", err)
	}

	userRows, err := r.db.QueryContext(ctx, "SELECT id, name FROM users ORDER BY name")
	if err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("query activity log users: %w", err)
	}
	defer userRows.Close()
	for userRows.Next() {
		var user AdminActivityLogUser
		if err := userRows.Scan(&user.ID, &user.Name); err != nil {
			return AdminActivityLogPage{}, fmt.Errorf("scan activity log user: %w", err)
		}
		result.Users = append(result.Users, user)
	}
	if err := userRows.Err(); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("read activity log users: %w", err)
	}
	if err := userRows.Close(); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("close activity log user rows: %w", err)
	}

	actionRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT action FROM activity_logs ORDER BY action")
	if err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("query activity log actions: %w", err)
	}
	defer actionRows.Close()
	for actionRows.Next() {
		var action string
		if err := actionRows.Scan(&action); err != nil {
			return AdminActivityLogPage{}, fmt.Errorf("scan activity log action: %w", err)
		}
		result.Actions = append(result.Actions, action)
	}
	if err := actionRows.Err(); err != nil {
		return AdminActivityLogPage{}, fmt.Errorf("read activity log actions: %w", err)
	}

	return result, nil
}

func buildAdminActivityLogFilters(filters map[string]string) (string, []any, error) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if keyword := strings.TrimSpace(filters["keyword"]); keyword != "" {
		conditions = append(conditions, "a.description LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	if userID := strings.TrimSpace(filters["user_id"]); userID != "" {
		id, err := strconv.ParseInt(userID, 10, 64)
		if err != nil || id < 1 {
			return "", nil, fmt.Errorf("%w: user_id", ErrInvalidAdminActivityLogFilter)
		}
		conditions = append(conditions, "a.user_id = ?")
		args = append(args, id)
	}
	if action := strings.TrimSpace(filters["action"]); action != "" {
		conditions = append(conditions, "a.action = ?")
		args = append(args, action)
	}
	for _, filter := range []struct {
		name       string
		comparison string
	}{{"date_from", ">="}, {"date_to", "<="}} {
		value := strings.TrimSpace(filters[filter.name])
		if value == "" {
			continue
		}
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %s", ErrInvalidAdminActivityLogFilter, filter.name)
		}
		conditions = append(conditions, "DATE(a.created_at) "+filter.comparison+" ?")
		args = append(args, date.Format("2006-01-02"))
	}
	if len(conditions) == 0 {
		return "", args, nil
	}
	return " WHERE " + strings.Join(conditions, " AND "), args, nil
}

func decodeActivityLogValues(value sql.NullString) (map[string]any, error) {
	if !value.Valid || value.String == "" || value.String == "null" {
		return nil, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(value.String), &decoded); err != nil {
		return nil, fmt.Errorf("decode activity log values: %w", err)
	}
	return decoded, nil
}

func AdminActivityLogPaginationLinks(filters map[string]string, page, lastPage int) []map[string]any {
	buildURL := func(targetPage int) string {
		query := url.Values{}
		for key, value := range filters {
			if strings.TrimSpace(value) != "" {
				query.Set(key, value)
			}
		}
		if targetPage > 1 {
			query.Set("page", strconv.Itoa(targetPage))
		}
		return "/admin/logs/activity?" + query.Encode()
	}
	link := func(label string, targetPage int, active bool) map[string]any {
		return map[string]any{"url": buildURL(targetPage), "label": label, "active": active}
	}

	var previousURL any
	if page > 1 {
		previousURL = buildURL(page - 1)
	}
	links := []map[string]any{{"url": previousURL, "label": "&laquo; Previous", "active": false}}
	if lastPage <= 5 {
		for current := 1; current <= lastPage; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
	} else {
		start := max(1, page-2)
		end := min(lastPage, page+2)
		if start > 1 {
			links = append(links, link("1", 1, page == 1))
			if start > 2 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
		}
		for current := start; current <= end; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
		if end < lastPage {
			if end < lastPage-1 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
			links = append(links, link(strconv.Itoa(lastPage), lastPage, page == lastPage))
		}
	}
	var nextURL any
	if page < lastPage {
		nextURL = buildURL(page + 1)
	}
	return append(links, map[string]any{"url": nextURL, "label": "Next &raquo;", "active": false})
}
