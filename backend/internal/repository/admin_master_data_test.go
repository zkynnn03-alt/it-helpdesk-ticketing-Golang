package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAdminMasterDataOptionalStringsTrackAbsentAndNullValues(t *testing.T) {
	var absent AdminMasterDataInput
	if err := json.Unmarshal([]byte(`{"name":"NETWORK"}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.Description.Present {
		t.Fatal("omitted description must remain unchanged during updates")
	}

	var cleared AdminMasterDataInput
	if err := json.Unmarshal([]byte(`{"name":"NETWORK","description":null}`), &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.Description.Present || cleared.Description.Value != nil {
		t.Fatal("explicit null description must clear the stored value")
	}
}

func TestValidateAdminMasterDataRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name     string
		resource string
		input    AdminMasterDataInput
		update   bool
		fields   []string
	}{
		{
			name:     "priority requires a valid level",
			resource: "priorities",
			input:    AdminMasterDataInput{Name: "Urgent", Level: intPointer(11)},
			fields:   []string{"level"},
		},
		{
			name:     "status rejects malformed color",
			resource: "statuses",
			input:    AdminMasterDataInput{Name: "Blocked", Order: intPointer(5), ColorHex: OptionalString{Present: true, Value: stringPointer("#invalid")}},
			fields:   []string{"color_hex"},
		},
		{
			name:     "department update requires active flag",
			resource: "departments",
			input:    AdminMasterDataInput{Name: "Operations"},
			update:   true,
			fields:   []string{"is_active"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			errs := ValidateAdminMasterData(test.resource, test.input, test.update)
			for _, field := range test.fields {
				if _, exists := errs[field]; !exists {
					t.Errorf("validation errors = %#v, missing %q", errs, field)
				}
			}
		})
	}
}

func intPointer(value int) *int {
	return &value
}

func stringPointer(value string) *string {
	return &value
}

func TestCreateAdminMasterDataRejectsDuplicateName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM categories WHERE name = \?\)`).
		WithArgs("NETWORK").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()

	_, err = NewTicketRepository(db).CreateAdminMasterData(context.Background(), "categories", AdminMasterDataInput{
		Name:      "NETWORK",
		ActorID:   1,
		ActorName: "Admin",
	})
	var validationErr *MasterDataValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("err = %v, want *MasterDataValidationError", err)
	}
	if validationErr.Errors["name"] == "" {
		t.Fatalf("validation errors = %#v, want name error", validationErr.Errors)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}

func TestGetAppearanceColorsAppliesDefaultFallbacks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT id, name, system_key, color_hex FROM statuses ORDER BY `order`").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "system_key", "color_hex"}).
			AddRow(1, "Terbuka", "open", nil).
			AddRow(2, "Custom", nil, "#123456"))
	mock.ExpectQuery("SELECT id, name, level, color_hex FROM priorities ORDER BY level").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "level", "color_hex"}).
			AddRow(3, "Critical", 4, nil).
			AddRow(4, "Urgent", 5, "#0EA5E9"))

	colors, err := NewTicketRepository(db).GetAppearanceColors(context.Background())
	if err != nil {
		t.Fatalf("GetAppearanceColors() error = %v", err)
	}
	if colors.Status["Terbuka"] != "#2563EB" || colors.StatusByID[1] != "#2563EB" ||
		colors.Status["Custom"] != "#123456" || colors.StatusByID[2] != "#123456" ||
		colors.Priority["Critical"] != "#DC2626" || colors.PriorityByID[3] != "#DC2626" ||
		colors.Priority["Urgent"] != "#0EA5E9" || colors.PriorityByID[4] != "#0EA5E9" {
		t.Fatalf("colors = %#v", colors)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}
