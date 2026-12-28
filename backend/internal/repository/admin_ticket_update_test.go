package repository

import (
	"database/sql"
	"testing"
)

func TestIsAllowedTicketStatusMatchesConfiguredWorkflow(t *testing.T) {
	tests := []struct {
		name    string
		current ticketStatus
		target  ticketStatus
		want    bool
	}{
		{
			name:    "open can move to in progress",
			current: ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}},
			target:  ticketStatus{ID: 2, Name: "In Progress", SystemKey: sql.NullString{String: "in_progress", Valid: true}, Active: true},
			want:    true,
		},
		{
			name:    "open cannot move directly back to another terminal name",
			current: ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}},
			target:  ticketStatus{ID: 2, Name: "Closed", SystemKey: sql.NullString{String: "closed", Valid: true}, Active: true},
			want:    false,
		},
		{
			name:    "in progress cannot move backwards to open",
			current: ticketStatus{ID: 2, Name: "In Progress", SystemKey: sql.NullString{String: "in_progress", Valid: true}},
			target:  ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}, Active: true},
			want:    false,
		},
		{
			name:    "active custom status may be selected",
			current: ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}},
			target:  ticketStatus{ID: 5, Name: "Escalated", Active: true},
			want:    true,
		},
		{
			name:    "resolved status is final",
			current: ticketStatus{ID: 4, Name: "Resolved", SystemKey: sql.NullString{String: "resolved", Valid: true}},
			target:  ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}, Active: true},
			want:    false,
		},
		{
			name:    "current status remains selectable",
			current: ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}, Active: false},
			target:  ticketStatus{ID: 1, Name: "Open", SystemKey: sql.NullString{String: "open", Valid: true}, Active: false},
			want:    true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isAllowedTicketStatus(test.current, test.target); got != test.want {
				t.Fatalf("isAllowedTicketStatus() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestValidateAdminTicketUpdateRequiresTrustedActorAndValidStatus(t *testing.T) {
	errs := ValidateAdminTicketUpdate(UpdateAdminTicketInput{
		ActorType:   "Guest",
		StatusID:    0,
		LockMinutes: 0,
	})

	for _, field := range []string{"actor_id", "actor_name", "actor_type", "status_id", "lock_minutes"} {
		if _, ok := errs[field]; !ok {
			t.Errorf("validation errors do not contain %q: %#v", field, errs)
		}
	}
}
