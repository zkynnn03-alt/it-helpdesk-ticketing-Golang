package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCreateAdminRBACRoleCommitsPermissionAssignmentsAndAudit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT\s+EXISTS\(SELECT 1 FROM permissions WHERE id = \? AND guard_name = 'web'\)`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO roles \(name, guard_name, created_at, updated_at\)\s+VALUES \(\?, 'web', \?, \?\)`).
		WithArgs("Helpdesk", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(8, 1))
	mock.ExpectExec(`DELETE FROM role_has_permissions WHERE role_id = \?`).
		WithArgs(int64(8)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO role_has_permissions \(permission_id, role_id\) VALUES \(\?, \?\)`).
		WithArgs(int64(1), int64(8)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT id, name FROM permissions WHERE guard_name = 'web' AND id IN \(\?\) ORDER BY name, id`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "view tickets"))
	mock.ExpectExec(`INSERT INTO activity_logs`).
		WithArgs(
			int64(42), "role_created", `Spatie\Permission\Models\Role`, int64(8),
			"Role Helpdesk dibuat oleh Admin", nil, sqlmock.AnyArg(), "192.0.2.1",
			"test-agent", sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	role, err := NewTicketRepository(db).CreateAdminRBACRole(
		context.Background(),
		AdminRBACRoleInput{Name: "Helpdesk", Permissions: []string{"1"}},
		AdminRBACActor{UserID: 42, Name: "Admin", IPAddress: "192.0.2.1", UserAgent: "test-agent"},
	)
	if err != nil {
		t.Fatalf("CreateAdminRBACRole() error = %v", err)
	}
	if role.ID != 8 || role.Name != "Helpdesk" || len(role.Permissions) != 1 ||
		role.Permissions[0].Name != "view tickets" {
		t.Fatalf("created role = %#v", role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}

func TestCreateAdminRBACRoleRollsBackWhenAuditFails(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	auditErr := errors.New("audit storage unavailable")
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO roles \(name, guard_name, created_at, updated_at\)\s+VALUES \(\?, 'web', \?, \?\)`).
		WithArgs("Helpdesk", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(8, 1))
	mock.ExpectExec(`DELETE FROM role_has_permissions WHERE role_id = \?`).
		WithArgs(int64(8)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO activity_logs`).
		WithArgs(
			int64(42), "role_created", `Spatie\Permission\Models\Role`, int64(8),
			"Role Helpdesk dibuat oleh Admin", nil, sqlmock.AnyArg(), "192.0.2.1",
			"test-agent", sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnError(auditErr)
	mock.ExpectRollback()

	_, err = NewTicketRepository(db).CreateAdminRBACRole(
		context.Background(),
		AdminRBACRoleInput{Name: "Helpdesk"},
		AdminRBACActor{UserID: 42, Name: "Admin", IPAddress: "192.0.2.1", UserAgent: "test-agent"},
	)
	if err == nil {
		t.Fatal("CreateAdminRBACRole() error = nil, want audit failure")
	}
	if !errors.Is(err, auditErr) {
		t.Fatalf("CreateAdminRBACRole() error = %v, want wrapped audit failure", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}
