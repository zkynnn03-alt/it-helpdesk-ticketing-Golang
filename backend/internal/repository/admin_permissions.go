package repository

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

type AdminPermission struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AdminPermissionPage struct {
	Data     []AdminPermission `json:"data"`
	Total    int64             `json:"total"`
	From     *int              `json:"from"`
	To       *int              `json:"to"`
	Page     int               `json:"-"`
	LastPage int               `json:"-"`
}

func (r *TicketRepository) ListAdminPermissions(ctx context.Context, page, perPage int) (AdminPermissionPage, error) {
	if r == nil || r.db == nil {
		return AdminPermissionPage{}, fmt.Errorf("ticket database is not configured")
	}
	if page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminPermissionPage{}, fmt.Errorf("invalid permission pagination")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM permissions
		WHERE guard_name = 'web'`).Scan(&total); err != nil {
		return AdminPermissionPage{}, fmt.Errorf("count admin permissions: %w", err)
	}

	result := AdminPermissionPage{
		Data:     make([]AdminPermission, 0),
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
		SELECT id, name
		FROM permissions
		WHERE guard_name = 'web'
		ORDER BY name, id
		LIMIT ? OFFSET ?`, perPage, (page-1)*perPage)
	if err != nil {
		return AdminPermissionPage{}, fmt.Errorf("query admin permissions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var permission AdminPermission
		if err := rows.Scan(&permission.ID, &permission.Name); err != nil {
			return AdminPermissionPage{}, fmt.Errorf("scan admin permission: %w", err)
		}
		result.Data = append(result.Data, permission)
	}
	if err := rows.Err(); err != nil {
		return AdminPermissionPage{}, fmt.Errorf("read admin permissions: %w", err)
	}

	return result, nil
}

func AdminPermissionPaginationLinks(page, lastPage int) []map[string]any {
	buildURL := func(targetPage int) string {
		query := url.Values{}
		if targetPage > 1 {
			query.Set("page", strconv.Itoa(targetPage))
		}
		return "/admin/permissions?" + query.Encode()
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
