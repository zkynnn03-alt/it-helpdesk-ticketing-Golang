package repository

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"strings"
	"time"
)

type AdminReport struct {
	DateFrom     string                 `json:"dateFrom"`
	DateTo       string                 `json:"dateTo"`
	TotalTickets int64                  `json:"totalTickets"`
	ByCategory   []AdminReportBreakdown `json:"byCategory"`
	ByStatus     []AdminReportBreakdown `json:"byStatus"`
	ByPriority   []AdminReportBreakdown `json:"byPriority"`
	Tickets      []AdminReportTicket    `json:"tickets"`
}

type AdminReportBreakdown struct {
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	ColorToken string  `json:"color_token,omitempty"`
	ColorHex   *string `json:"color_hex,omitempty"`
}

type AdminReportTicket struct {
	ID                 int64                      `json:"id"`
	TicketNumber       string                     `json:"ticket_number"`
	Title              string                     `json:"title"`
	ReporterName       string                     `json:"reporter_name"`
	ReporterDepartment string                     `json:"reporter_department"`
	CreatedAt          time.Time                  `json:"created_at"`
	Category           *AdminReportTicketCategory `json:"category"`
	Priority           *AdminReportTicketPriority `json:"priority"`
	Status             *AdminReportTicketStatus   `json:"status"`
}

type AdminReportTicketCategory struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AdminReportTicketPriority struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type AdminReportTicketStatus struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

func (r *TicketRepository) GetAdminReport(ctx context.Context, dateFrom, dateTo string) (AdminReport, error) {
	if r == nil || r.db == nil {
		return AdminReport{}, fmt.Errorf("ticket database is not configured")
	}

	report := AdminReport{
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM tickets
		WHERE DATE(created_at) >= ? AND DATE(created_at) <= ?`,
		dateFrom, dateTo,
	).Scan(&report.TotalTickets); err != nil {
		return AdminReport{}, fmt.Errorf("count admin report tickets: %w", err)
	}

	var err error
	if report.ByCategory, err = r.adminReportCategories(ctx, dateFrom, dateTo); err != nil {
		return AdminReport{}, err
	}
	if report.ByStatus, err = r.adminReportStatuses(ctx, dateFrom, dateTo); err != nil {
		return AdminReport{}, err
	}
	if report.ByPriority, err = r.adminReportPriorities(ctx, dateFrom, dateTo); err != nil {
		return AdminReport{}, err
	}
	if report.Tickets, err = r.adminReportTickets(ctx, dateFrom, dateTo, 50); err != nil {
		return AdminReport{}, err
	}
	return report, nil
}

func (r *TicketRepository) ExportAdminReport(
	ctx context.Context,
	dateFrom, dateTo, printedAt string,
) ([]byte, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("ticket database is not configured")
	}

	categories, err := r.adminReportCategories(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	statuses, err := r.adminReportStatuses(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	priorities, err := r.adminReportPriorities(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	tickets, err := r.adminReportTickets(ctx, dateFrom, dateTo, 0)
	if err != nil {
		return nil, err
	}
	total := len(tickets)

	var buffer bytes.Buffer
	buffer.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(&buffer)
	rows := [][]string{
		{"REKAPITULASI LAYANAN IT HELPDESK"},
		{"Periode", dateFrom + " s/d " + dateTo},
		{"Total Tiket", fmt.Sprint(total)},
		{"Dicetak Pada", printedAt},
		{},
		{"DISTRIBUSI KATEGORI"},
		{"Kategori", "Jumlah"},
	}
	for _, category := range categories {
		rows = append(rows, []string{category.Name, fmt.Sprint(category.Count)})
	}
	rows = append(rows, []string{}, []string{"DISTRIBUSI STATUS"}, []string{"Status", "Jumlah"})
	for _, status := range statuses {
		rows = append(rows, []string{status.Name, fmt.Sprint(status.Count)})
	}
	rows = append(rows, []string{}, []string{"DISTRIBUSI PRIORITAS"}, []string{"Prioritas", "Jumlah"})
	for _, priority := range priorities {
		rows = append(rows, []string{priority.Name, fmt.Sprint(priority.Count)})
	}
	rows = append(rows,
		[]string{},
		[]string{"DETAIL TIKET"},
		[]string{"Nomor Tiket", "Waktu Dibuat", "Judul Kendala", "Pelapor", "Departemen", "Kategori", "Prioritas", "Status"},
	)
	for _, ticket := range tickets {
		categoryName := "-"
		if ticket.Category != nil {
			categoryName = ticket.Category.Name
		}
		priorityName := ""
		if ticket.Priority != nil {
			priorityName = ticket.Priority.Name
		}
		statusName := ""
		if ticket.Status != nil {
			statusName = ticket.Status.Name
		}
		rows = append(rows, []string{
			ticket.TicketNumber,
			ticket.CreatedAt.Format("2006-01-02 15:04"),
			ticket.Title,
			ticket.ReporterName,
			ticket.ReporterDepartment,
			categoryName,
			reportPriorityLabel(priorityName),
			reportStatusLabel(statusName),
		})
	}
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("write admin report CSV: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush admin report CSV: %w", err)
	}
	return buffer.Bytes(), nil
}

func (r *TicketRepository) adminReportCategories(ctx context.Context, dateFrom, dateTo string) ([]AdminReportBreakdown, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.name, COUNT(t.id)
		FROM categories AS c
		LEFT JOIN tickets AS t
			ON t.category_id = c.id
			AND DATE(t.created_at) >= ? AND DATE(t.created_at) <= ?
		WHERE c.is_active = 1
		GROUP BY c.id, c.name
		ORDER BY c.id`, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query admin report categories: %w", err)
	}
	defer rows.Close()

	breakdown := make([]AdminReportBreakdown, 0)
	for rows.Next() {
		var item AdminReportBreakdown
		if err := rows.Scan(&item.Name, &item.Count); err != nil {
			return nil, fmt.Errorf("scan admin report category: %w", err)
		}
		breakdown = append(breakdown, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin report categories: %w", err)
	}
	return breakdown, nil
}

func (r *TicketRepository) adminReportStatuses(ctx context.Context, dateFrom, dateTo string) ([]AdminReportBreakdown, error) {
	query := "SELECT s.name, COUNT(t.id), s.color_token, s.color_hex, s.system_key " +
		"FROM statuses AS s " +
		"LEFT JOIN tickets AS t ON t.status_id = s.id AND DATE(t.created_at) >= ? AND DATE(t.created_at) <= ? " +
		"WHERE s.is_active = 1 " +
		"GROUP BY s.id, s.name, s.color_token, s.color_hex, s.system_key, s.`order` " +
		"ORDER BY s.`order`"
	rows, err := r.db.QueryContext(ctx, query, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query admin report statuses: %w", err)
	}
	defer rows.Close()

	breakdown := make([]AdminReportBreakdown, 0)
	for rows.Next() {
		var item AdminReportBreakdown
		var colorHex, systemKey sql.NullString
		if err := rows.Scan(&item.Name, &item.Count, &item.ColorToken, &colorHex, &systemKey); err != nil {
			return nil, fmt.Errorf("scan admin report status: %w", err)
		}
		if colorHex.Valid && colorHex.String != "" {
			item.ColorHex = &colorHex.String
		} else {
			hex := statusDefaultColor(item.Name, systemKey)
			item.ColorHex = &hex
		}
		breakdown = append(breakdown, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin report statuses: %w", err)
	}
	return breakdown, nil
}

func (r *TicketRepository) adminReportPriorities(ctx context.Context, dateFrom, dateTo string) ([]AdminReportBreakdown, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.name, COUNT(t.id), p.color_token, p.color_hex, p.level
		FROM priorities AS p
		LEFT JOIN tickets AS t
			ON t.priority_id = p.id
			AND DATE(t.created_at) >= ? AND DATE(t.created_at) <= ?
		WHERE p.is_active = 1
		GROUP BY p.id, p.name, p.color_token, p.color_hex, p.level
		ORDER BY p.level`, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query admin report priorities: %w", err)
	}
	defer rows.Close()

	breakdown := make([]AdminReportBreakdown, 0)
	for rows.Next() {
		var item AdminReportBreakdown
		var colorHex sql.NullString
		var level int
		if err := rows.Scan(&item.Name, &item.Count, &item.ColorToken, &colorHex, &level); err != nil {
			return nil, fmt.Errorf("scan admin report priority: %w", err)
		}
		if colorHex.Valid && colorHex.String != "" {
			item.ColorHex = &colorHex.String
		} else {
			hex := priorityDefaultColor(item.Name, level)
			item.ColorHex = &hex
		}
		breakdown = append(breakdown, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin report priorities: %w", err)
	}
	return breakdown, nil
}

func (r *TicketRepository) adminReportTickets(
	ctx context.Context,
	dateFrom, dateTo string,
	limit int,
) ([]AdminReportTicket, error) {
	query := `
		SELECT
			t.id, t.ticket_number, t.title, t.reporter_name, t.reporter_department, t.created_at,
			c.id, c.name,
			p.id, p.name, p.color_token, p.color_hex,
			s.id, s.name, s.color_token, s.color_hex
		FROM tickets AS t
		LEFT JOIN categories AS c ON c.id = t.category_id
		LEFT JOIN priorities AS p ON p.id = t.priority_id
		LEFT JOIN statuses AS s ON s.id = t.status_id
		WHERE DATE(t.created_at) >= ? AND DATE(t.created_at) <= ?
		ORDER BY t.id DESC`
	args := []any{dateFrom, dateTo}
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query admin report tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]AdminReportTicket, 0)
	for rows.Next() {
		var ticket AdminReportTicket
		var categoryID, priorityID, statusID sql.NullInt64
		var categoryName sql.NullString
		var priorityName, priorityColorToken, priorityColorHex sql.NullString
		var statusName, statusColorToken, statusColorHex sql.NullString
		if err := rows.Scan(
			&ticket.ID, &ticket.TicketNumber, &ticket.Title, &ticket.ReporterName, &ticket.ReporterDepartment, &ticket.CreatedAt,
			&categoryID, &categoryName,
			&priorityID, &priorityName, &priorityColorToken, &priorityColorHex,
			&statusID, &statusName, &statusColorToken, &statusColorHex,
		); err != nil {
			return nil, fmt.Errorf("scan admin report ticket: %w", err)
		}
		if categoryID.Valid {
			ticket.Category = &AdminReportTicketCategory{ID: categoryID.Int64, Name: categoryName.String}
		}
		if priorityID.Valid {
			ticket.Priority = &AdminReportTicketPriority{
				ID:         priorityID.Int64,
				Name:       priorityName.String,
				ColorToken: priorityColorToken.String,
			}
			if priorityColorHex.Valid {
				ticket.Priority.ColorHex = &priorityColorHex.String
			}
		}
		if statusID.Valid {
			ticket.Status = &AdminReportTicketStatus{
				ID:         statusID.Int64,
				Name:       statusName.String,
				ColorToken: statusColorToken.String,
			}
			if statusColorHex.Valid {
				ticket.Status.ColorHex = &statusColorHex.String
			}
		}
		tickets = append(tickets, ticket)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin report tickets: %w", err)
	}
	return tickets, nil
}

func statusDefaultColor(name string, systemKey sql.NullString) string {
	defaults := map[string]string{
		"Open":        "#2563EB",
		"In Progress": "#F59E0B",
		"Waiting":     "#7C3AED",
		"Resolved":    "#16A34A",
	}
	if color, exists := defaults[name]; exists {
		return color
	}
	if systemKey.Valid {
		if color, exists := map[string]string{
			"open":        "#2563EB",
			"in_progress": "#F59E0B",
			"waiting":     "#7C3AED",
			"resolved":    "#16A34A",
		}[systemKey.String]; exists {
			return color
		}
	}
	return "#64748B"
}

func priorityDefaultColor(name string, level int) string {
	if color, exists := map[string]string{
		"Low":      "#16A34A",
		"Medium":   "#EAB308",
		"High":     "#EA580C",
		"Critical": "#DC2626",
	}[name]; exists {
		return color
	}
	if color, exists := map[int]string{
		1: "#16A34A",
		2: "#EAB308",
		3: "#EA580C",
		4: "#DC2626",
	}[level]; exists {
		return color
	}
	return "#64748B"
}

func reportPriorityLabel(name string) string {
	if name == "" {
		return "-"
	}
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "critical"):
		return "Critical"
	case strings.Contains(lower, "high"):
		return "Tinggi"
	case strings.Contains(lower, "medium"):
		return "Sedang"
	case strings.Contains(lower, "low"):
		return "Rendah"
	default:
		return name
	}
}

func reportStatusLabel(name string) string {
	if name == "" {
		return "-"
	}
	switch strings.ToLower(name) {
	case "open":
		return "Terbuka"
	case "assigned":
		return "Ditugaskan"
	case "in progress", "in_progress":
		return "Proses"
	case "waiting":
		return "Menunggu"
	case "resolved":
		return "Selesai"
	case "closed":
		return "Ditutup"
	default:
		return name
	}
}
