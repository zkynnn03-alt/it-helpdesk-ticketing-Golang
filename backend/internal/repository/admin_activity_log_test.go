package repository

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

func TestBuildAdminActivityLogFilters(t *testing.T) {
	where, args, err := buildAdminActivityLogFilters(map[string]string{
		"keyword":   "login",
		"user_id":   "7",
		"action":    "user_login",
		"date_from": "2026-11-01",
		"date_to":   "2026-11-24",
	})
	if err != nil {
		t.Fatalf("build filters: %v", err)
	}
	if where != " WHERE a.description LIKE ? AND a.user_id = ? AND a.action = ? AND DATE(a.created_at) >= ? AND DATE(a.created_at) <= ?" {
		t.Fatalf("where = %q", where)
	}
	wantArgs := []any{"%login%", int64(7), "user_login", "2026-11-01", "2026-11-24"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestBuildAdminActivityLogFiltersRejectsInvalidIDsAndDates(t *testing.T) {
	for _, filters := range []map[string]string{
		{"user_id": "0"},
		{"user_id": "not-an-id"},
		{"date_from": "2026-13-01"},
		{"date_to": "yesterday"},
	} {
		_, _, err := buildAdminActivityLogFilters(filters)
		if !errors.Is(err, ErrInvalidAdminActivityLogFilter) {
			t.Errorf("filters %#v error = %v, want invalid activity-log filter", filters, err)
		}
	}
}

func TestDecodeActivityLogValues(t *testing.T) {
	decoded, err := decodeActivityLogValues(sql.NullString{String: `{"status":"Open","attempt":2}`, Valid: true})
	if err != nil {
		t.Fatalf("decode values: %v", err)
	}
	if decoded["status"] != "Open" || decoded["attempt"] != float64(2) {
		t.Fatalf("decoded = %#v", decoded)
	}

	decoded, err = decodeActivityLogValues(sql.NullString{})
	if err != nil || decoded != nil {
		t.Fatalf("null decode = %#v, %v; want nil, nil", decoded, err)
	}
}
