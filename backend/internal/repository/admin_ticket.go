package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type AdminTicketPage struct {
	Data     []AdminTicket `json:"data"`
	Total    int64         `json:"total"`
	From     *int          `json:"from"`
	To       *int          `json:"to"`
	Page     int           `json:"-"`
	LastPage int           `json:"-"`
}

type AdminTicket struct {
	ID                 int64                  `json:"id"`
	TicketNumber       string                 `json:"ticket_number"`
	ReporterName       string                 `json:"reporter_name"`
	ReporterDepartment string                 `json:"reporter_department"`
	Title              string                 `json:"title"`
	DepartmentID       *int64                 `json:"department_id"`
	UpdatedAt          time.Time              `json:"updated_at"`
	CreatedAt          time.Time              `json:"created_at"`
	Category           *AdminTicketCategory   `json:"category"`
	Department         *AdminTicketDepartment `json:"department"`
	Priority           *AdminTicketPriority   `json:"priority"`
	Status             AdminTicketStatus      `json:"status"`
	PIC                *AdminTicketPIC        `json:"pic"`
}

type AdminTicketCategory struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AdminTicketDepartment struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

type AdminTicketPriority struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Level      int     `json:"level"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type AdminTicketStatus struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	SystemKey  *string `json:"system_key"`
	Order      int     `json:"order"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type AdminTicketPIC struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (r *TicketRepository) ListAdminTickets(ctx context.Context, filters map[string]string, page, perPage int) (AdminTicketPage, error) {
	if r == nil || r.db == nil {
		return AdminTicketPage{}, fmt.Errorf("ticket database is not configured")
	}
	if page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminTicketPage{}, fmt.Errorf("invalid ticket pagination")
	}

	where, args, err := buildAdminTicketFilters(filters)
	if err != nil {
		return AdminTicketPage{}, err
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM tickets AS t" + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return AdminTicketPage{}, fmt.Errorf("count admin tickets: %w", err)
	}

	result := AdminTicketPage{
		Data:     make([]AdminTicket, 0),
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

	query := `
		SELECT
			t.id, t.ticket_number, t.reporter_name, t.reporter_department, t.title,
			t.department_id, t.updated_at, t.created_at,
			c.id, c.name,
			d.id, d.name, d.code,
			p.id, p.name, p.level, p.color_token, p.color_hex,
			s.id, s.name, s.system_key, s.` + "`order`" + `, s.color_token, s.color_hex,
			u.id, u.name
		FROM tickets AS t
		LEFT JOIN categories AS c ON c.id = t.category_id
		LEFT JOIN departemen AS d ON d.id = t.department_id
		LEFT JOIN priorities AS p ON p.id = t.priority_id
		LEFT JOIN statuses AS s ON s.id = t.status_id
		LEFT JOIN users AS u ON u.id = t.pic_id` + where + `
		ORDER BY t.id DESC
		LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return AdminTicketPage{}, fmt.Errorf("query admin tickets: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ticket AdminTicket
		var departmentID sql.NullInt64
		var categoryID, departmentRelID, priorityID, statusID, picID sql.NullInt64
		var categoryName, departmentName, departmentCode sql.NullString
		var priorityName, priorityColorToken, priorityColorHex sql.NullString
		var statusName, statusSystemKey, statusColorToken, statusColorHex sql.NullString
		var picName sql.NullString
		var priorityLevel, statusOrder sql.NullInt64

		if err := rows.Scan(
			&ticket.ID, &ticket.TicketNumber, &ticket.ReporterName, &ticket.ReporterDepartment, &ticket.Title,
			&departmentID, &ticket.UpdatedAt, &ticket.CreatedAt,
			&categoryID, &categoryName,
			&departmentRelID, &departmentName, &departmentCode,
			&priorityID, &priorityName, &priorityLevel, &priorityColorToken, &priorityColorHex,
			&statusID, &statusName, &statusSystemKey, &statusOrder, &statusColorToken, &statusColorHex,
			&picID, &picName,
		); err != nil {
			return AdminTicketPage{}, fmt.Errorf("scan admin ticket: %w", err)
		}

		if departmentID.Valid {
			ticket.DepartmentID = &departmentID.Int64
		}
		if categoryID.Valid {
			ticket.Category = &AdminTicketCategory{ID: categoryID.Int64, Name: categoryName.String}
		}
		if departmentRelID.Valid {
			ticket.Department = &AdminTicketDepartment{
				ID:   departmentRelID.Int64,
				Name: departmentName.String,
			}
			if departmentCode.Valid {
				ticket.Department.Code = &departmentCode.String
			}
		}
		if priorityID.Valid {
			ticket.Priority = &AdminTicketPriority{
				ID:         priorityID.Int64,
				Name:       priorityName.String,
				Level:      int(priorityLevel.Int64),
				ColorToken: priorityColorToken.String,
			}
			if priorityColorHex.Valid {
				ticket.Priority.ColorHex = &priorityColorHex.String
			}
		}
		if statusID.Valid {
			ticket.Status = AdminTicketStatus{
				ID:         statusID.Int64,
				Name:       statusName.String,
				Order:      int(statusOrder.Int64),
				ColorToken: statusColorToken.String,
			}
			ticket.Status.SystemKey = nullStringPointer(statusSystemKey)
			if statusColorHex.Valid {
				ticket.Status.ColorHex = &statusColorHex.String
			}
		}
		if picID.Valid {
			ticket.PIC = &AdminTicketPIC{ID: picID.Int64, Name: picName.String}
		}
		result.Data = append(result.Data, ticket)
	}
	if err := rows.Err(); err != nil {
		return AdminTicketPage{}, fmt.Errorf("read admin tickets: %w", err)
	}
	return result, nil
}

func buildAdminTicketFilters(filters map[string]string) (string, []any, error) {
	conditions := make([]string, 0, 9)
	args := make([]any, 0, 11)

	if keyword := strings.TrimSpace(filters["keyword"]); keyword != "" {
		conditions = append(conditions, "(t.ticket_number LIKE ? OR t.title LIKE ? OR t.reporter_name LIKE ?)")
		pattern := "%" + keyword + "%"
		args = append(args, pattern, pattern, pattern)
	}

	for filter, column := range map[string]string{
		"status_id":     "t.status_id",
		"priority_id":   "t.priority_id",
		"category_id":   "t.category_id",
		"department_id": "t.department_id",
		"pic_id":        "t.pic_id",
	} {
		value := strings.TrimSpace(filters[filter])
		if value == "" {
			continue
		}
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			return "", nil, fmt.Errorf("invalid %s filter", filter)
		}
		conditions = append(conditions, column+" = ?")
		args = append(args, id)
	}

	if reporterName := strings.TrimSpace(filters["reporter_name"]); reporterName != "" {
		conditions = append(conditions, "t.reporter_name LIKE ?")
		args = append(args, "%"+reporterName+"%")
	}

	for filter, comparison := range map[string]string{
		"date_from": ">=",
		"date_to":   "<=",
	} {
		value := strings.TrimSpace(filters[filter])
		if value == "" {
			continue
		}
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return "", nil, fmt.Errorf("invalid %s filter", filter)
		}
		conditions = append(conditions, "DATE(t.created_at) "+comparison+" ?")
		args = append(args, date.Format("2006-01-02"))
	}

	if len(conditions) == 0 {
		return "", args, nil
	}
	return " WHERE " + strings.Join(conditions, " AND "), args, nil
}

func AdminTicketPaginationLinks(filters map[string]string, page, lastPage int) []map[string]any {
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
		return "/admin/tiket?" + query.Encode()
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
	links = append(links, map[string]any{"url": nextURL, "label": "Next &raquo;", "active": false})
	return links
}
