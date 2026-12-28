package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type AdminDashboard struct {
	Metrics           AdminDashboardMetrics           `json:"metrics"`
	CategoryBreakdown []AdminDashboardCategoryCount   `json:"categoryBreakdown"`
	UrgentTickets     []AdminDashboardTicket          `json:"urgentTickets"`
	ITeam             []AdminDashboardTeamMember      `json:"itTeam"`
	WorkflowStatuses  map[string]AdminDashboardStatus `json:"workflowStatuses"`
}

type AdminDashboardMetrics struct {
	Total      int64 `json:"total"`
	Open       int64 `json:"open"`
	InProgress int64 `json:"in_progress"`
	Waiting    int64 `json:"waiting"`
	Resolved   int64 `json:"resolved"`
	Unresolved int64 `json:"unresolved"`
	Urgent     int64 `json:"urgent"`
}

type AdminDashboardCategoryCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type AdminDashboardStatus struct {
	Name     string `json:"name"`
	ColorHex string `json:"color_hex"`
}

type AdminDashboardTeamMember struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	TotalHandled int    `json:"total_handled"`
	InProgress   int    `json:"in_progress"`
	Waiting      int    `json:"waiting"`
	Resolved     int    `json:"resolved"`
}

type AdminDashboardTicket struct {
	ID                 int64                         `json:"id"`
	TicketNumber       string                        `json:"ticket_number"`
	Title              string                        `json:"title"`
	ReporterName       string                        `json:"reporter_name"`
	ReporterDepartment string                        `json:"reporter_department"`
	CreatedAt          time.Time                     `json:"created_at"`
	Category           *AdminDashboardTicketCategory `json:"category"`
	Priority           *AdminDashboardTicketPriority `json:"priority"`
	Status             *AdminDashboardTicketStatus   `json:"status"`
}

type AdminDashboardTicketCategory struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AdminDashboardTicketPriority struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Level      int     `json:"level"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type AdminDashboardTicketStatus struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type dashboardStatus struct {
	id        int64
	name      string
	systemKey sql.NullString
	colorHex  sql.NullString
}

type dashboardStaff struct {
	id   int64
	name string
	role string
}

func (r *TicketRepository) GetAdminDashboard(ctx context.Context) (AdminDashboard, error) {
	if r == nil || r.db == nil {
		return AdminDashboard{}, fmt.Errorf("ticket database is not configured")
	}

	statuses, err := r.loadDashboardStatuses(ctx)
	if err != nil {
		return AdminDashboard{}, err
	}
	highPriorityIDs, err := r.loadHighPriorityIDs(ctx)
	if err != nil {
		return AdminDashboard{}, err
	}
	metrics, err := r.dashboardMetrics(ctx, statuses, highPriorityIDs)
	if err != nil {
		return AdminDashboard{}, err
	}
	categories, err := r.dashboardCategoryBreakdown(ctx)
	if err != nil {
		return AdminDashboard{}, err
	}
	urgentTickets, err := r.dashboardUrgentTickets(ctx, statuses, highPriorityIDs)
	if err != nil {
		return AdminDashboard{}, err
	}
	team, err := r.dashboardTeam(ctx, statuses)
	if err != nil {
		return AdminDashboard{}, err
	}

	return AdminDashboard{
		Metrics:           metrics,
		CategoryBreakdown: categories,
		UrgentTickets:     urgentTickets,
		ITeam:             team,
		WorkflowStatuses:  dashboardWorkflowStatuses(statuses),
	}, nil
}

func (r *TicketRepository) loadDashboardStatuses(ctx context.Context) ([]dashboardStatus, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, system_key, color_hex
		FROM statuses
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query dashboard statuses: %w", err)
	}
	defer rows.Close()

	statuses := make([]dashboardStatus, 0)
	for rows.Next() {
		var status dashboardStatus
		if err := rows.Scan(&status.id, &status.name, &status.systemKey, &status.colorHex); err != nil {
			return nil, fmt.Errorf("scan dashboard status: %w", err)
		}
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard statuses: %w", err)
	}
	return statuses, nil
}

func (r *TicketRepository) loadHighPriorityIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id
		FROM priorities
		WHERE name IN ('High', 'Critical')
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query dashboard priorities: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan dashboard priority: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard priorities: %w", err)
	}
	return ids, nil
}

func (r *TicketRepository) dashboardMetrics(
	ctx context.Context,
	statuses []dashboardStatus,
	highPriorityIDs []int64,
) (AdminDashboardMetrics, error) {
	ids := dashboardStatusIDs(statuses)
	inProgressIDs := append([]int64{}, ids["in_progress"]...)
	legacyAssignedID := dashboardLegacyStatusID(statuses, "Assigned")
	if legacyAssignedID != 0 {
		inProgressIDs = append(inProgressIDs, legacyAssignedID)
	}
	resolvedIDs := append([]int64{}, ids["resolved"]...)
	legacyClosedID := dashboardLegacyStatusID(statuses, "Closed")
	if legacyClosedID != 0 {
		resolvedIDs = append(resolvedIDs, legacyClosedID)
	}

	total, err := countTickets(ctx, r.db, "")
	if err != nil {
		return AdminDashboardMetrics{}, err
	}
	open, err := countTicketsForIDs(ctx, r.db, ids["open"])
	if err != nil {
		return AdminDashboardMetrics{}, err
	}
	inProgress, err := countTicketsForIDs(ctx, r.db, inProgressIDs)
	if err != nil {
		return AdminDashboardMetrics{}, err
	}
	waiting, err := countTicketsForIDs(ctx, r.db, ids["waiting"])
	if err != nil {
		return AdminDashboardMetrics{}, err
	}
	resolved, err := countTicketsForIDs(ctx, r.db, resolvedIDs)
	if err != nil {
		return AdminDashboardMetrics{}, err
	}

	unresolvedCondition, unresolvedArgs := notInCondition("status_id", resolvedIDs)
	unresolved, err := countTickets(ctx, r.db, unresolvedCondition, unresolvedArgs...)
	if err != nil {
		return AdminDashboardMetrics{}, err
	}

	urgentConditions := make([]string, 0, 2)
	urgentArgs := make([]any, 0, len(highPriorityIDs)+len(resolvedIDs))
	if len(highPriorityIDs) > 0 {
		condition, args := inCondition("priority_id", highPriorityIDs)
		urgentConditions = append(urgentConditions, condition)
		urgentArgs = append(urgentArgs, args...)
	} else {
		urgentConditions = append(urgentConditions, "1 = 0")
	}
	unresolvedCondition, unresolvedArgs = notInCondition("status_id", resolvedIDs)
	urgentConditions = append(urgentConditions, unresolvedCondition)
	urgentArgs = append(urgentArgs, unresolvedArgs...)
	urgent, err := countTickets(ctx, r.db, strings.Join(urgentConditions, " AND "), urgentArgs...)
	if err != nil {
		return AdminDashboardMetrics{}, err
	}

	return AdminDashboardMetrics{
		Total:      total,
		Open:       open,
		InProgress: inProgress,
		Waiting:    waiting,
		Resolved:   resolved,
		Unresolved: unresolved,
		Urgent:     urgent,
	}, nil
}

func (r *TicketRepository) dashboardCategoryBreakdown(ctx context.Context) ([]AdminDashboardCategoryCount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.name, COUNT(t.id)
		FROM categories AS c
		LEFT JOIN tickets AS t ON t.category_id = c.id
		WHERE c.is_active = 1
		GROUP BY c.id, c.name
		ORDER BY COUNT(t.id) DESC`)
	if err != nil {
		return nil, fmt.Errorf("query dashboard category breakdown: %w", err)
	}
	defer rows.Close()

	categories := make([]AdminDashboardCategoryCount, 0)
	for rows.Next() {
		var category AdminDashboardCategoryCount
		if err := rows.Scan(&category.Name, &category.Count); err != nil {
			return nil, fmt.Errorf("scan dashboard category: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard categories: %w", err)
	}
	return categories, nil
}

func (r *TicketRepository) dashboardUrgentTickets(
	ctx context.Context,
	statuses []dashboardStatus,
	highPriorityIDs []int64,
) ([]AdminDashboardTicket, error) {
	statusIDs := dashboardStatusIDs(statuses)
	resolvedIDs := append([]int64{}, statusIDs["resolved"]...)
	if id := dashboardLegacyStatusID(statuses, "Closed"); id != 0 {
		resolvedIDs = append(resolvedIDs, id)
	}

	conditions := make([]string, 0, 2)
	args := make([]any, 0, len(highPriorityIDs)+len(resolvedIDs)+1)
	if len(resolvedIDs) > 0 {
		condition, conditionArgs := notInCondition("t.status_id", resolvedIDs)
		conditions = append(conditions, condition)
		args = append(args, conditionArgs...)
	}

	attentionConditions := make([]string, 0, 2)
	if openIDs := statusIDs["open"]; len(openIDs) > 0 {
		condition, conditionArgs := inCondition("t.status_id", openIDs)
		attentionConditions = append(attentionConditions, condition)
		args = append(args, conditionArgs...)
	}
	if len(highPriorityIDs) > 0 {
		condition, conditionArgs := inCondition("t.priority_id", highPriorityIDs)
		attentionConditions = append(attentionConditions, condition)
		args = append(args, conditionArgs...)
	}
	if len(attentionConditions) > 0 {
		conditions = append(conditions, "("+strings.Join(attentionConditions, " OR ")+")")
	}

	query := `
		SELECT
			t.id, t.ticket_number, t.title, t.reporter_name, t.reporter_department, t.created_at,
			c.id, c.name,
			p.id, p.name, p.level, p.color_token, p.color_hex,
			s.id, s.name, s.color_token, s.color_hex
		FROM tickets AS t
		LEFT JOIN categories AS c ON c.id = t.category_id
		LEFT JOIN priorities AS p ON p.id = t.priority_id
		LEFT JOIN statuses AS s ON s.id = t.status_id`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY t.created_at DESC LIMIT 8"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query dashboard urgent tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]AdminDashboardTicket, 0)
	for rows.Next() {
		var ticket AdminDashboardTicket
		var categoryID, priorityID, statusID sql.NullInt64
		var categoryName sql.NullString
		var priorityName, priorityColorToken, priorityColorHex sql.NullString
		var statusName, statusColorToken, statusColorHex sql.NullString
		var priorityLevel sql.NullInt64

		if err := rows.Scan(
			&ticket.ID, &ticket.TicketNumber, &ticket.Title, &ticket.ReporterName, &ticket.ReporterDepartment, &ticket.CreatedAt,
			&categoryID, &categoryName,
			&priorityID, &priorityName, &priorityLevel, &priorityColorToken, &priorityColorHex,
			&statusID, &statusName, &statusColorToken, &statusColorHex,
		); err != nil {
			return nil, fmt.Errorf("scan dashboard urgent ticket: %w", err)
		}
		if categoryID.Valid {
			ticket.Category = &AdminDashboardTicketCategory{ID: categoryID.Int64, Name: categoryName.String}
		}
		if priorityID.Valid {
			ticket.Priority = &AdminDashboardTicketPriority{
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
			ticket.Status = &AdminDashboardTicketStatus{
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
		return nil, fmt.Errorf("iterate dashboard urgent tickets: %w", err)
	}
	return tickets, nil
}

func (r *TicketRepository) dashboardTeam(ctx context.Context, statuses []dashboardStatus) ([]AdminDashboardTeamMember, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.id, u.name, r.name
		FROM users AS u
		JOIN model_has_roles AS m ON m.model_id = u.id AND m.model_type = ?
		JOIN roles AS r ON r.id = m.role_id
		WHERE r.guard_name = 'web' AND r.name IN ('IT Staff', 'Superadmin')
		ORDER BY u.name, r.id`, `App\Models\User`)
	if err != nil {
		return nil, fmt.Errorf("query dashboard IT staff: %w", err)
	}
	defer rows.Close()

	staff := make([]dashboardStaff, 0)
	staffByID := make(map[int64]int)
	for rows.Next() {
		var member dashboardStaff
		if err := rows.Scan(&member.id, &member.name, &member.role); err != nil {
			return nil, fmt.Errorf("scan dashboard IT staff: %w", err)
		}
		if _, exists := staffByID[member.id]; exists {
			continue
		}
		staffByID[member.id] = len(staff)
		staff = append(staff, member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard IT staff: %w", err)
	}

	team := make([]AdminDashboardTeamMember, len(staff))
	if len(staff) == 0 {
		return team, nil
	}

	handledIDs := make([]map[int64]struct{}, len(staff))
	staffByName := make(map[string][]int)
	staffIDs := make([]int64, 0, len(staff))
	for i, member := range staff {
		handledIDs[i] = make(map[int64]struct{})
		staffByName[member.name] = append(staffByName[member.name], i)
		staffIDs = append(staffIDs, member.id)
		team[i] = AdminDashboardTeamMember{ID: member.id, Name: member.name, Role: member.role}
	}

	currentQuery, currentArgs := inQuery("pic_id", staffIDs)
	currentRows, err := r.db.QueryContext(ctx, "SELECT id, pic_id FROM tickets WHERE "+currentQuery, currentArgs...)
	if err != nil {
		return nil, fmt.Errorf("query current dashboard ticket assignments: %w", err)
	}
	for currentRows.Next() {
		var ticketID, picID int64
		if err := currentRows.Scan(&ticketID, &picID); err != nil {
			_ = currentRows.Close()
			return nil, fmt.Errorf("scan current dashboard ticket assignment: %w", err)
		}
		if index, exists := staffByID[picID]; exists {
			handledIDs[index][ticketID] = struct{}{}
		}
	}
	if err := currentRows.Err(); err != nil {
		_ = currentRows.Close()
		return nil, fmt.Errorf("iterate current dashboard ticket assignments: %w", err)
	}
	if err := currentRows.Close(); err != nil {
		return nil, fmt.Errorf("close current dashboard ticket assignments: %w", err)
	}

	historyRows, err := r.db.QueryContext(ctx, `
		SELECT ticket_id, old_value, new_value
		FROM ticket_histories
		WHERE action = 'pic_assigned'`)
	if err != nil {
		return nil, fmt.Errorf("query historical dashboard ticket assignments: %w", err)
	}
	for historyRows.Next() {
		var ticketID int64
		var oldValue, newValue sql.NullString
		if err := historyRows.Scan(&ticketID, &oldValue, &newValue); err != nil {
			_ = historyRows.Close()
			return nil, fmt.Errorf("scan historical dashboard ticket assignment: %w", err)
		}
		for _, value := range []sql.NullString{newValue, oldValue} {
			if !value.Valid || value.String == "Belum ditugaskan" || value.String == "Tidak ada" {
				continue
			}
			for _, index := range staffByName[value.String] {
				handledIDs[index][ticketID] = struct{}{}
			}
		}
	}
	if err := historyRows.Err(); err != nil {
		_ = historyRows.Close()
		return nil, fmt.Errorf("iterate historical dashboard ticket assignments: %w", err)
	}
	if err := historyRows.Close(); err != nil {
		return nil, fmt.Errorf("close historical dashboard ticket assignments: %w", err)
	}

	allHandledIDs := make(map[int64]struct{})
	for i, ids := range handledIDs {
		team[i].TotalHandled = len(ids)
		for id := range ids {
			allHandledIDs[id] = struct{}{}
		}
	}
	if len(allHandledIDs) == 0 {
		return team, nil
	}

	statusIDsByTicket := make(map[int64]int64, len(allHandledIDs))
	ids := make([]int64, 0, len(allHandledIDs))
	for id := range allHandledIDs {
		ids = append(ids, id)
	}
	for start := 0; start < len(ids); start += 500 {
		end := start + 500
		if end > len(ids) {
			end = len(ids)
		}
		query, args := inQuery("id", ids[start:end])
		statusRows, err := r.db.QueryContext(ctx, "SELECT id, status_id FROM tickets WHERE "+query, args...)
		if err != nil {
			return nil, fmt.Errorf("query dashboard handled ticket statuses: %w", err)
		}
		for statusRows.Next() {
			var ticketID int64
			var statusID sql.NullInt64
			if err := statusRows.Scan(&ticketID, &statusID); err != nil {
				_ = statusRows.Close()
				return nil, fmt.Errorf("scan dashboard handled ticket status: %w", err)
			}
			if statusID.Valid {
				statusIDsByTicket[ticketID] = statusID.Int64
			}
		}
		if err := statusRows.Err(); err != nil {
			_ = statusRows.Close()
			return nil, fmt.Errorf("iterate dashboard handled ticket statuses: %w", err)
		}
		if err := statusRows.Close(); err != nil {
			return nil, fmt.Errorf("close dashboard handled ticket statuses: %w", err)
		}
	}

	workflowIDs := dashboardStatusIDs(statuses)
	inProgressIDs := append([]int64{}, workflowIDs["in_progress"]...)
	if id := dashboardLegacyStatusID(statuses, "Assigned"); id != 0 {
		inProgressIDs = append(inProgressIDs, id)
	}
	resolvedIDs := append([]int64{}, workflowIDs["resolved"]...)
	if id := dashboardLegacyStatusID(statuses, "Closed"); id != 0 {
		resolvedIDs = append(resolvedIDs, id)
	}
	for i, ticketIDs := range handledIDs {
		for ticketID := range ticketIDs {
			statusID, exists := statusIDsByTicket[ticketID]
			if !exists {
				continue
			}
			switch {
			case containsID(inProgressIDs, statusID):
				team[i].InProgress++
			case len(workflowIDs["waiting"]) > 0 && statusID == workflowIDs["waiting"][0]:
				team[i].Waiting++
			case containsID(resolvedIDs, statusID):
				team[i].Resolved++
			}
		}
	}
	return team, nil
}

func dashboardWorkflowStatuses(statuses []dashboardStatus) map[string]AdminDashboardStatus {
	result := make(map[string]AdminDashboardStatus)
	for _, status := range statuses {
		if !status.systemKey.Valid {
			continue
		}
		switch status.systemKey.String {
		case "open", "in_progress", "waiting", "resolved":
			colorHex := status.colorHex.String
			if colorHex == "" {
				colorHex = map[string]string{
					"open":        "#2563EB",
					"in_progress": "#F59E0B",
					"waiting":     "#7C3AED",
					"resolved":    "#16A34A",
				}[status.systemKey.String]
			}
			result[status.systemKey.String] = AdminDashboardStatus{Name: status.name, ColorHex: colorHex}
		}
	}
	return result
}

func dashboardStatusIDs(statuses []dashboardStatus) map[string][]int64 {
	ids := make(map[string][]int64)
	for _, status := range statuses {
		if status.systemKey.Valid {
			switch status.systemKey.String {
			case "open", "in_progress", "waiting", "resolved":
				ids[status.systemKey.String] = append(ids[status.systemKey.String], status.id)
			}
		}
	}
	return ids
}

func dashboardLegacyStatusID(statuses []dashboardStatus, name string) int64 {
	for _, status := range statuses {
		if !status.systemKey.Valid && strings.EqualFold(status.name, name) {
			return status.id
		}
	}
	return 0
}

func countTickets(ctx context.Context, db *sql.DB, condition string, args ...any) (int64, error) {
	query := "SELECT COUNT(*) FROM tickets"
	if condition != "" {
		query += " WHERE " + condition
	}
	var count int64
	if err := db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count dashboard tickets: %w", err)
	}
	return count, nil
}

func countTicketsForIDs(ctx context.Context, db *sql.DB, ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	condition, args := inCondition("status_id", ids)
	return countTickets(ctx, db, condition, args...)
}

func inCondition(column string, ids []int64) (string, []any) {
	condition, args := inQuery(column, ids)
	return condition, args
}

func notInCondition(column string, ids []int64) (string, []any) {
	if len(ids) == 0 {
		return "1 = 1", nil
	}
	condition, args := inQuery(column, ids)
	return strings.Replace(condition, " IN ", " NOT IN ", 1), args
}

func inQuery(column string, ids []int64) (string, []any) {
	marks := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marks[i] = "?"
		args[i] = id
	}
	return column + " IN (" + strings.Join(marks, ", ") + ")", args
}

func containsID(ids []int64, value int64) bool {
	for _, id := range ids {
		if id == value {
			return true
		}
	}
	return false
}
