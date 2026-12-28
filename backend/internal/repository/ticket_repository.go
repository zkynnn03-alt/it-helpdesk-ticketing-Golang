package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type PublicTicket struct {
	TicketNumber string       `json:"ticket_number"`
	Title        string       `json:"title"`
	Category     string       `json:"category"`
	Status       PublicStatus `json:"status"`
	CreatedAt    time.Time    `json:"created_at"`
	ResolvedAt   *time.Time   `json:"resolved_at"`
}

type PublicStatus struct {
	Name       string  `json:"name"`
	SystemKey  *string `json:"system_key"`
	ColorToken string  `json:"color_token"`
	ColorHex   *string `json:"color_hex"`
}

type TicketRepository struct {
	db               *sql.DB
	assignedLockMins int
}

func NewTicketRepository(db *sql.DB) *TicketRepository {
	return NewTicketRepositoryWithLockMinutes(db, 30)
}

func NewTicketRepositoryWithLockMinutes(db *sql.DB, lockMinutes int) *TicketRepository {
	return &TicketRepository{db: db, assignedLockMins: lockMinutes}
}

func (r *TicketRepository) lockMinutes() int {
	if r == nil || r.assignedLockMins < 1 || r.assignedLockMins > 240 {
		return 30
	}
	return r.assignedLockMins
}

func (r *TicketRepository) GetPublicTicket(ctx context.Context, ticketNumber string) (PublicTicket, error) {
	if r == nil || r.db == nil {
		return PublicTicket{}, fmt.Errorf("ticket database is not configured")
	}

	const query = `
		SELECT
			t.ticket_number,
			t.title,
			c.name,
			s.name,
			s.system_key,
			s.color_token,
			s.color_hex,
			t.created_at,
			t.resolved_at
		FROM tickets AS t
		JOIN categories AS c ON c.id = t.category_id
		JOIN statuses AS s ON s.id = t.status_id
		WHERE UPPER(t.ticket_number) = ?
		LIMIT 1`

	var ticket PublicTicket
	var systemKey, colorHex sql.NullString
	var resolvedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, ticketNumber).Scan(
		&ticket.TicketNumber,
		&ticket.Title,
		&ticket.Category,
		&ticket.Status.Name,
		&systemKey,
		&ticket.Status.ColorToken,
		&colorHex,
		&ticket.CreatedAt,
		&resolvedAt,
	)
	if err != nil {
		return PublicTicket{}, fmt.Errorf("query public ticket: %w", err)
	}

	if systemKey.Valid {
		ticket.Status.SystemKey = &systemKey.String
	}
	if colorHex.Valid {
		ticket.Status.ColorHex = &colorHex.String
	}
	if resolvedAt.Valid {
		ticket.ResolvedAt = &resolvedAt.Time
	}

	return ticket, nil
}
