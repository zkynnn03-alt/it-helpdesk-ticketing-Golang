package repository

import (
	"database/sql"
	"testing"
)

func TestDashboardLegacyStatusIDMatchesMySQLCaseInsensitiveNameLookup(t *testing.T) {
	statuses := []dashboardStatus{
		{id: 7, name: "closed"},
		{id: 8, name: "Closed", systemKey: sql.NullString{String: "resolved", Valid: true}},
	}

	if id := dashboardLegacyStatusID(statuses, "Closed"); id != 7 {
		t.Fatalf("legacy closed status ID = %d, want 7", id)
	}
}
