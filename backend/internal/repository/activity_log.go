package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

func insertTicketActivityLog(
	ctx context.Context,
	tx *sql.Tx,
	userID *int64,
	action string,
	ticketID int64,
	description string,
	oldValues, newValues map[string]any,
	ipAddress, userAgent string,
	createdAt time.Time,
) error {
	var oldJSON, newJSON any
	if oldValues != nil {
		encoded, err := json.Marshal(oldValues)
		if err != nil {
			return fmt.Errorf("encode old activity values: %w", err)
		}
		oldJSON = string(encoded)
	}
	if newValues != nil {
		encoded, err := json.Marshal(newValues)
		if err != nil {
			return fmt.Errorf("encode new activity values: %w", err)
		}
		newJSON = string(encoded)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO activity_logs (
			user_id, action, subject_type, subject_id, description,
			old_values, new_values, ip_address, user_agent, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, action, "App\\Models\\Ticket", ticketID, description, oldJSON, newJSON,
		nullableText(ipAddress), nullableText(userAgent), createdAt, createdAt,
	); err != nil {
		return fmt.Errorf("insert ticket activity log: %w", err)
	}
	return nil
}
