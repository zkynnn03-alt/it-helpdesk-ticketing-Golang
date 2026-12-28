package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

func TestDecodeAdminTicketUpdateAcceptsFormValuesAndNullableFields(t *testing.T) {
	request := httptest.NewRequest("PUT", "/", strings.NewReader(`{
		"status_id":"4",
		"priority_id":"2",
		"department_id":null,
		"department_id_provided":true,
		"pic_id":"",
		"resolution_notes":"Sudah diperbaiki",
		"note":"Dicek"
	}`))

	input, validationErrors, err := decodeAdminTicketUpdate(request)
	if err != nil {
		t.Fatalf("decodeAdminTicketUpdate() error = %v", err)
	}
	if len(validationErrors) != 0 {
		t.Fatalf("decodeAdminTicketUpdate() validation errors = %#v", validationErrors)
	}
	if input.StatusID != 4 || input.PriorityID == nil || *input.PriorityID != 2 {
		t.Fatalf("decoded status/priority = %d/%v", input.StatusID, input.PriorityID)
	}
	if input.DepartmentID != nil || !input.DepartmentIDProvided || input.PICID != nil {
		t.Fatalf("decoded nullable IDs = department:%v provided:%t pic:%v", input.DepartmentID, input.DepartmentIDProvided, input.PICID)
	}
	if input.ResolutionNotes == nil || *input.ResolutionNotes != "Sudah diperbaiki" || input.Note != "Dicek" {
		t.Fatalf("decoded notes = resolution:%v note:%q", input.ResolutionNotes, input.Note)
	}
}

func TestDecodeAdminTicketUpdateRejectsWrongTypesAndTrailingJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "invalid status", body: `{"status_id":true}`, want: "status_id"},
		{name: "invalid note", body: `{"status_id":4,"note":123}`, want: "note"},
		{name: "trailing JSON", body: `{"status_id":4} {}`, want: "invalid_json"},
		{name: "unknown field", body: `{"status_id":4,"unexpected":true}`, want: "invalid_json"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("PUT", "/", strings.NewReader(test.body))
			_, validationErrors, err := decodeAdminTicketUpdate(request)
			if test.want == "invalid_json" {
				if err == nil {
					t.Fatal("decodeAdminTicketUpdate() error = nil, want invalid JSON error")
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeAdminTicketUpdate() error = %v", err)
			}
			if _, ok := validationErrors[test.want]; !ok {
				t.Fatalf("decodeAdminTicketUpdate() errors = %#v, want %q", validationErrors, test.want)
			}
		})
	}
}

func TestDecodeAdminTicketReopenAllowsMissingOrNullNote(t *testing.T) {
	for _, body := range []string{`{}`, `{"note":null}`} {
		request := httptest.NewRequest("POST", "/", strings.NewReader(body))
		input, validationErrors, err := decodeAdminTicketReopen(request)
		if err != nil {
			t.Fatalf("decodeAdminTicketReopen(%s) error = %v", body, err)
		}
		if len(validationErrors) != 0 || input.Note != "" {
			t.Fatalf("decodeAdminTicketReopen(%s) = %#v, %#v", body, input, validationErrors)
		}
	}
}

func TestDecodeAdminTicketUpdateEnforcesFieldLengthLimits(t *testing.T) {
	body := `{"status_id":4,"resolution_notes":"` + strings.Repeat("x", 5001) +
		`","note":"` + strings.Repeat("y", 2001) + `"}`
	request := httptest.NewRequest("PUT", "/", strings.NewReader(body))
	input, validationErrors, err := decodeAdminTicketUpdate(request)
	if err != nil {
		t.Fatalf("decodeAdminTicketUpdate() error = %v", err)
	}
	for field, message := range repository.ValidateAdminTicketUpdate(input) {
		validationErrors[field] = message
	}
	if _, ok := validationErrors["resolution_notes"]; !ok {
		t.Fatalf("validation errors = %#v, want oversized resolution_notes error", validationErrors)
	}
	if _, ok := validationErrors["note"]; !ok {
		t.Fatalf("validation errors = %#v, want oversized note error", validationErrors)
	}
}
