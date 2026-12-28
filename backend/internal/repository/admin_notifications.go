package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

var ErrAdminNotificationNotFound = errors.New("admin notification not found")

type AdminNotificationPage struct {
	Data        []AdminNotification `json:"data"`
	CurrentPage int                 `json:"current_page"`
	From        *int                `json:"from"`
	LastPage    int                 `json:"last_page"`
	Links       []map[string]any    `json:"links"`
	NextPageURL *string             `json:"next_page_url"`
	PrevPageURL *string             `json:"prev_page_url"`
	Total       int64               `json:"total"`
	UnreadCount int64               `json:"unread_count"`
}

type AdminNotification struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	ReadAt    *time.Time     `json:"read_at"`
	CreatedAt time.Time      `json:"created_at"`
	Data      map[string]any `json:"data"`
}

func (r *TicketRepository) UnreadAdminNotificationCount(ctx context.Context, userID int64) (int64, error) {
	if r == nil || r.db == nil {
		return 0, fmt.Errorf("ticket database is not configured")
	}
	if userID < 1 {
		return 0, fmt.Errorf("invalid admin notification user")
	}
	var count int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM notifications
		WHERE notifiable_type = ? AND notifiable_id = ? AND read_at IS NULL`,
		userModelType, userID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread admin notifications: %w", err)
	}
	return count, nil
}

func (r *TicketRepository) ListAdminNotifications(
	ctx context.Context,
	userID int64,
	page, perPage int,
) (AdminNotificationPage, error) {
	if r == nil || r.db == nil {
		return AdminNotificationPage{}, fmt.Errorf("ticket database is not configured")
	}
	if userID < 1 || page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminNotificationPage{}, fmt.Errorf("invalid admin notification request")
	}

	var result AdminNotificationPage
	result.CurrentPage = page
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(read_at IS NULL), 0)
		FROM notifications
		WHERE notifiable_type = ? AND notifiable_id = ?`, userModelType, userID,
	).Scan(&result.Total, &result.UnreadCount); err != nil {
		return AdminNotificationPage{}, fmt.Errorf("count admin notifications: %w", err)
	}

	result.Data = make([]AdminNotification, 0)
	result.LastPage = max(1, int((result.Total+int64(perPage)-1)/int64(perPage)))
	offset := (page - 1) * perPage
	if result.Total > 0 && offset < int(result.Total) {
		from := offset + 1
		result.From = &from
	}
	if err := r.loadAdminNotificationPage(ctx, userID, page, perPage, &result); err != nil {
		return AdminNotificationPage{}, err
	}
	result.Links = adminNotificationPaginationLinks(page, result.LastPage)
	if page > 1 {
		previous := adminNotificationPageURL(page - 1)
		result.PrevPageURL = &previous
	}
	if page < result.LastPage {
		next := adminNotificationPageURL(page + 1)
		result.NextPageURL = &next
	}
	return result, nil
}

func (r *TicketRepository) loadAdminNotificationPage(
	ctx context.Context,
	userID int64,
	page, perPage int,
	result *AdminNotificationPage,
) error {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, type, data, read_at, created_at
		FROM notifications
		WHERE notifiable_type = ? AND notifiable_id = ?
		ORDER BY read_at ASC, created_at DESC
		LIMIT ? OFFSET ?`, userModelType, userID, perPage, (page-1)*perPage)
	if err != nil {
		return fmt.Errorf("query admin notifications: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item AdminNotification
		var data string
		var readAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.Type, &data, &readAt, &item.CreatedAt); err != nil {
			return fmt.Errorf("scan admin notification: %w", err)
		}
		if readAt.Valid {
			item.ReadAt = &readAt.Time
		}
		if err := json.Unmarshal([]byte(data), &item.Data); err != nil {
			return fmt.Errorf("decode admin notification data: %w", err)
		}
		result.Data = append(result.Data, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read admin notifications: %w", err)
	}
	return nil
}

func (r *TicketRepository) MarkAdminNotificationAsRead(ctx context.Context, userID int64, notificationID string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("ticket database is not configured")
	}
	if userID < 1 || !ValidNotificationID(notificationID) {
		return ErrAdminNotificationNotFound
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE notifications
		SET read_at = COALESCE(read_at, ?), updated_at = ?
		WHERE id = ? AND notifiable_type = ? AND notifiable_id = ?`,
		time.Now(), time.Now(), notificationID, userModelType, userID)
	if err != nil {
		return fmt.Errorf("mark admin notification as read: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check admin notification update: %w", err)
	}
	if affected == 0 {
		var exists int
		err := r.db.QueryRowContext(ctx, `
			SELECT 1 FROM notifications
			WHERE id = ? AND notifiable_type = ? AND notifiable_id = ?`,
			notificationID, userModelType, userID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAdminNotificationNotFound
		}
		if err != nil {
			return fmt.Errorf("verify admin notification: %w", err)
		}
	}
	return nil
}

func (r *TicketRepository) MarkAllAdminNotificationsAsRead(ctx context.Context, userID int64) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("ticket database is not configured")
	}
	if userID < 1 {
		return fmt.Errorf("invalid admin notification user")
	}
	if _, err := r.db.ExecContext(ctx, `
		UPDATE notifications
		SET read_at = ?, updated_at = ?
		WHERE notifiable_type = ? AND notifiable_id = ? AND read_at IS NULL`,
		time.Now(), time.Now(), userModelType, userID); err != nil {
		return fmt.Errorf("mark all admin notifications as read: %w", err)
	}
	return nil
}

func ValidNotificationID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for index, char := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if char != '-' {
				return false
			}
			continue
		}
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
			return false
		}
	}
	return true
}

func adminNotificationPageURL(page int) string {
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	return "/admin/notifikasi?" + query.Encode()
}

func adminNotificationPaginationLinks(page, lastPage int) []map[string]any {
	var previousURL any
	if page > 1 {
		previousURL = adminNotificationPageURL(page - 1)
	}
	links := []map[string]any{{"url": previousURL, "label": "&laquo; Previous", "active": false}}
	if lastPage <= 5 {
		for current := 1; current <= lastPage; current++ {
			links = append(links, map[string]any{
				"url": adminNotificationPageURL(current), "label": strconv.Itoa(current), "active": current == page,
			})
		}
	} else {
		start := max(1, page-2)
		end := min(lastPage, page+2)
		if start > 1 {
			links = append(links, map[string]any{"url": adminNotificationPageURL(1), "label": "1", "active": page == 1})
			if start > 2 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
		}
		for current := start; current <= end; current++ {
			links = append(links, map[string]any{
				"url": adminNotificationPageURL(current), "label": strconv.Itoa(current), "active": current == page,
			})
		}
		if end < lastPage {
			if end < lastPage-1 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
			links = append(links, map[string]any{
				"url": adminNotificationPageURL(lastPage), "label": strconv.Itoa(lastPage), "active": page == lastPage,
			})
		}
	}
	var nextURL any
	if page < lastPage {
		nextURL = adminNotificationPageURL(page + 1)
	}
	return append(links, map[string]any{"url": nextURL, "label": "Next &raquo;", "active": false})
}
