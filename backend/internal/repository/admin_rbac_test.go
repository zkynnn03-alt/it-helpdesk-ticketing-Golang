package repository

import (
	"strings"
	"testing"
)

func TestValidateAdminRBACUserPreservesRequiredAndOptionalPasswordRules(t *testing.T) {
	tests := []struct {
		name     string
		input    AdminRBACUserInput
		update   bool
		wantKeys []string
	}{
		{
			name: "create requires password and role",
			input: AdminRBACUserInput{
				Name: "Budi", Email: "budi@example.test",
			},
			wantKeys: []string{"password", "role"},
		},
		{
			name: "update allows an unchanged password",
			input: AdminRBACUserInput{
				Name: "Budi", Email: "budi@example.test", Role: "IT Staff",
			},
			update: true,
		},
		{
			name: "password confirmation is required when changing password",
			input: AdminRBACUserInput{
				Name: "Budi", Email: "budi@example.test", Password: "password123", Role: "IT Staff",
			},
			update:   true,
			wantKeys: []string{"password"},
		},
		{
			name: "email and name limits are enforced",
			input: AdminRBACUserInput{
				Name: strings.Repeat("x", 101), Email: "not-an-email", Role: "IT Staff",
			},
			update:   true,
			wantKeys: []string{"name", "email"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			errors := ValidateAdminRBACUser(test.input, test.update)
			if len(errors) != len(test.wantKeys) {
				t.Fatalf("validation errors = %#v; want fields %v", errors, test.wantKeys)
			}
			for _, key := range test.wantKeys {
				if errors[key] == "" {
					t.Errorf("validation errors = %#v; missing %q", errors, key)
				}
			}
		})
	}
}

func TestValidateAdminRBACRoleValidatesNameAndPermissionIDs(t *testing.T) {
	tests := []struct {
		name     string
		input    AdminRBACRoleInput
		wantKeys []string
	}{
		{name: "valid role", input: AdminRBACRoleInput{Name: "Helpdesk", Permissions: []string{"1", "2"}}},
		{name: "required name", input: AdminRBACRoleInput{Permissions: []string{}}, wantKeys: []string{"name"}},
		{name: "rejects empty permission identifier", input: AdminRBACRoleInput{Name: "Helpdesk", Permissions: []string{""}}, wantKeys: []string{"permissions"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			errors := ValidateAdminRBACRole(test.input)
			if len(errors) != len(test.wantKeys) {
				t.Fatalf("validation errors = %#v; want fields %v", errors, test.wantKeys)
			}
			for _, key := range test.wantKeys {
				if errors[key] == "" {
					t.Errorf("validation errors = %#v; missing %q", errors, key)
				}
			}
		})
	}
}
