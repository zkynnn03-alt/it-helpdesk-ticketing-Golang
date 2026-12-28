package repository

import (
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestAdminTicketLockPreservesPICAndSuperadminRules(t *testing.T) {
	now := time.Now()
	picID := int64(7)
	pic := &AdminTicketPIC{ID: picID, Name: "Assigned Staff"}

	lock := adminTicketLock(
		AuthenticatedUser{ID: 8, Roles: []string{"Superadmin"}},
		pic,
		sql.NullInt64{Int64: picID, Valid: true},
		sql.NullTime{Time: now.Add(-time.Minute), Valid: true},
		sql.NullTime{Time: now.Add(time.Minute), Valid: true},
		false,
		30,
	)
	if !lock.IsLocked || lock.CanEdit || !lock.CanForceTakeOver || lock.CanTakeOver {
		t.Fatalf("active PIC lock permissions = %#v", lock)
	}

	lock = adminTicketLock(
		AuthenticatedUser{ID: 8, Roles: []string{"IT Staff"}},
		pic,
		sql.NullInt64{Int64: picID, Valid: true},
		sql.NullTime{Time: now.Add(-time.Hour), Valid: true},
		sql.NullTime{Time: now.Add(-time.Minute), Valid: true},
		false,
		30,
	)
	if !lock.IsExpired || lock.IsLocked || !lock.CanEdit || !lock.CanTakeOver || lock.CanForceTakeOver {
		t.Fatalf("expired PIC lock permissions = %#v", lock)
	}
}

func TestValidateAdminTicketCreateRequiresCompleteFields(t *testing.T) {
	errs := ValidateAdminTicketCreate(CreateAdminTicketInput{
		ActorID: 42, ActorName: "Staff", ActorType: "IT Staff",
	})
	for _, field := range []string{"reporter_name", "reporter_department", "title", "description", "category_id"} {
		if _, ok := errs[field]; !ok {
			t.Errorf("validation errors = %#v, want %q error", errs, field)
		}
	}
}

func TestAllowedAdminTicketStatusIDsUsesTicketWorkflow(t *testing.T) {
	openKey := "open"
	inProgressKey := "in_progress"
	waitingKey := "waiting"
	resolvedKey := "resolved"

	statuses := []AdminTicketStatus{
		{ID: 1, Name: "Open", SystemKey: &openKey},
		{ID: 2, Name: "In Progress", SystemKey: &inProgressKey},
		{ID: 3, Name: "Waiting", SystemKey: &waitingKey},
		{ID: 4, Name: "Resolved", SystemKey: &resolvedKey},
		{ID: 5, Name: "Custom"},
	}

	tests := []struct {
		name     string
		current  AdminTicketDetailStatus
		expected []int64
	}{
		{
			name:     "open",
			current:  AdminTicketDetailStatus{ID: 1, Name: "Open", SystemKey: &openKey},
			expected: []int64{1, 2, 3, 4, 5},
		},
		{
			name:     "resolved is final",
			current:  AdminTicketDetailStatus{ID: 4, Name: "Resolved", SystemKey: &resolvedKey},
			expected: []int64{4},
		},
		{
			name:     "inactive current status remains selectable",
			current:  AdminTicketDetailStatus{ID: 6, Name: "Retired"},
			expected: []int64{6, 1, 2, 3, 4, 5},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			currentStatuses := statuses
			if test.current.ID == 6 {
				currentStatuses = append([]AdminTicketStatus{{
					ID:   test.current.ID,
					Name: test.current.Name,
				}}, statuses...)
			}
			got := allowedAdminTicketStatusIDs(test.current, currentStatuses)
			if !reflect.DeepEqual(got, test.expected) {
				t.Fatalf("allowedAdminTicketStatusIDs() = %v, want %v", got, test.expected)
			}
		})
	}
}

func TestAdminTicketDetailTicketIncludesFormIDsInJSON(t *testing.T) {
	priorityID := int64(3)
	payload, err := json.Marshal(AdminTicketDetailTicket{
		PriorityID:    &priorityID,
		StatusID:      2,
		CanBeResolved: true,
	})
	if err != nil {
		t.Fatalf("marshal admin ticket detail: %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatalf("unmarshal admin ticket detail: %v", err)
	}
	if fields["priority_id"] != float64(priorityID) || fields["status_id"] != float64(2) || fields["can_be_resolved"] != true {
		t.Fatalf("admin ticket form fields = %#v", fields)
	}
}

func TestInsertInactiveAdminTicketStatusKeepsDisplayOrder(t *testing.T) {
	statuses := []AdminTicketStatus{
		{ID: 1, Name: "Open", Order: 1},
		{ID: 3, Name: "Waiting", Order: 3},
	}

	got := insertAdminTicketStatus(statuses, AdminTicketStatus{ID: 2, Name: "In Progress", Order: 2})
	for index, wantID := range []int64{1, 2, 3} {
		if got[index].ID != wantID {
			t.Fatalf("status order = %#v, want IDs [1 2 3]", got)
		}
	}
}
