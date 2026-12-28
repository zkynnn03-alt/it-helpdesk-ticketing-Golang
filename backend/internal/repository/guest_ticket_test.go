package repository

import (
	"strings"
	"testing"
)

func TestValidateGuestTicket(t *testing.T) {
	tests := []struct {
		name      string
		input     CreateGuestTicketInput
		wantField string
	}{
		{
			name: "valid input is normalized",
			input: CreateGuestTicketInput{
				ReporterName:       "  Budi Santoso ",
				ReporterDepartment: " TRL ",
				CategoryID:         1,
				Description:        "  Komputer tidak menyala sejak pagi.  ",
			},
		},
		{
			name: "unsupported department",
			input: CreateGuestTicketInput{
				ReporterName:       "Budi",
				ReporterDepartment: "Finance",
				CategoryID:         1,
				Description:        "Komputer tidak menyala sejak pagi.",
			},
			wantField: "reporter_department",
		},
		{
			name: "name length counts Unicode characters",
			input: CreateGuestTicketInput{
				ReporterName:       strings.Repeat("é", 101),
				ReporterDepartment: "TRL",
				CategoryID:         1,
				Description:        "Komputer tidak menyala sejak pagi.",
			},
			wantField: "reporter_name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateGuestTicket(&tt.input)
			if tt.wantField != "" {
				if _, ok := errs[tt.wantField]; !ok {
					t.Fatalf("validation errors = %v, want field %q", errs, tt.wantField)
				}
				return
			}
			if len(errs) != 0 {
				t.Fatalf("validation errors = %v, want none", errs)
			}
			if tt.input.ReporterName != "Budi Santoso" ||
				tt.input.ReporterDepartment != "TRL" ||
				tt.input.Description != "Komputer tidak menyala sejak pagi." {
				t.Fatalf("input was not normalized: %+v", tt.input)
			}
		})
	}
}
