package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrAdminRBACNotFound  = errors.New("admin RBAC record not found")
	ErrAdminRBACConflict  = errors.New("admin RBAC record conflicts with existing data")
	ErrAdminRBACProtected = errors.New("admin RBAC record is protected")
)

type AdminRBACActor struct {
	UserID    int64
	Name      string
	IPAddress string
	UserAgent string
}

type AdminRBACRole struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Permissions []AdminPermission `json:"permissions"`
}

type AdminRBACUser struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Email string          `json:"email"`
	Roles []AdminRBACRole `json:"roles"`
}

type AdminRBACPage[T any] struct {
	Data     []T   `json:"data"`
	Total    int64 `json:"total"`
	From     *int  `json:"from"`
	To       *int  `json:"to"`
	Page     int   `json:"-"`
	LastPage int   `json:"-"`
}

type AdminRBACUserInput struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	Role                 string `json:"role"`
	ActorID              int64  `json:"actor_id"`
	ActorName            string `json:"actor_name"`
	IPAddress            string `json:"ip_address"`
	UserAgent            string `json:"user_agent"`
}

type AdminRBACRoleInput struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

func (r *TicketRepository) ListAdminRBACRoles(ctx context.Context) ([]AdminRBACRole, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("ticket database is not configured")
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name
		FROM roles
		WHERE guard_name = 'web'
		ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("query admin RBAC roles: %w", err)
	}
	defer rows.Close()

	roles := make([]AdminRBACRole, 0)
	for rows.Next() {
		var role AdminRBACRole
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, fmt.Errorf("scan admin RBAC role: %w", err)
		}
		role.Permissions = make([]AdminPermission, 0)
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin RBAC roles: %w", err)
	}
	return roles, nil
}

func (r *TicketRepository) ListAdminRBACPermissions(ctx context.Context) ([]AdminPermission, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("ticket database is not configured")
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name
		FROM permissions
		WHERE guard_name = 'web'
		ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("query admin RBAC permissions: %w", err)
	}
	defer rows.Close()
	permissions := make([]AdminPermission, 0)
	for rows.Next() {
		var permission AdminPermission
		if err := rows.Scan(&permission.ID, &permission.Name); err != nil {
			return nil, fmt.Errorf("scan admin RBAC permission: %w", err)
		}
		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin RBAC permissions: %w", err)
	}
	return permissions, nil
}

func (r *TicketRepository) ListAdminRBACUsers(
	ctx context.Context,
	keyword, roleName string,
	page, perPage int,
) (AdminRBACPage[AdminRBACUser], error) {
	if r == nil || r.db == nil {
		return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("ticket database is not configured")
	}
	if page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("invalid admin RBAC pagination")
	}
	where, args := adminRBACUserFilter(keyword, roleName)
	var total int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM users AS u`+where, args...).Scan(&total); err != nil {
		return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("count admin RBAC users: %w", err)
	}
	result := newAdminRBACPage[AdminRBACUser](total, page, perPage)
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, perPage, (page-1)*perPage, userModelType)
	rows, err := r.db.QueryContext(ctx, `
		SELECT selected_users.id, selected_users.name, selected_users.email, r.id, r.name
		FROM (
			SELECT u.id, u.name, u.email, u.created_at
			FROM users AS u`+where+`
			ORDER BY u.created_at DESC, u.id DESC
			LIMIT ? OFFSET ?
		) AS selected_users
		LEFT JOIN model_has_roles AS m
			ON m.model_id = selected_users.id AND m.model_type = ?
		LEFT JOIN roles AS r ON r.id = m.role_id AND r.guard_name = 'web'
		ORDER BY selected_users.created_at DESC, selected_users.id DESC, r.name`,
		queryArgs...,
	)
	if err != nil {
		return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("query admin RBAC users: %w", err)
	}
	defer rows.Close()

	byID := make(map[int64]int)
	for rows.Next() {
		var user AdminRBACUser
		var roleID sql.NullInt64
		var roleName sql.NullString
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &roleID, &roleName); err != nil {
			return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("scan admin RBAC user: %w", err)
		}
		index, exists := byID[user.ID]
		if !exists {
			user.Roles = make([]AdminRBACRole, 0)
			index = len(result.Data)
			byID[user.ID] = index
			result.Data = append(result.Data, user)
		}
		if roleID.Valid && roleName.Valid {
			result.Data[index].Roles = append(result.Data[index].Roles, AdminRBACRole{
				ID: roleID.Int64, Name: roleName.String,
				Permissions: make([]AdminPermission, 0),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return AdminRBACPage[AdminRBACUser]{}, fmt.Errorf("read admin RBAC users: %w", err)
	}
	return result, nil
}

func (r *TicketRepository) GetAdminRBACUser(ctx context.Context, userID int64) (AdminRBACUser, error) {
	if r == nil || r.db == nil {
		return AdminRBACUser{}, fmt.Errorf("ticket database is not configured")
	}
	var user AdminRBACUser
	if err := r.db.QueryRowContext(ctx, `
		SELECT id, name, email
		FROM users
		WHERE id = ?`, userID).Scan(&user.ID, &user.Name, &user.Email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminRBACUser{}, ErrAdminRBACNotFound
		}
		return AdminRBACUser{}, fmt.Errorf("load admin RBAC user: %w", err)
	}
	roles, err := r.listAdminRBACUserRoles(ctx, userID)
	if err != nil {
		return AdminRBACUser{}, err
	}
	user.Roles = roles
	return user, nil
}

func (r *TicketRepository) ListAdminRBACRolePage(
	ctx context.Context,
	keyword string,
	page, perPage int,
) (AdminRBACPage[AdminRBACRole], error) {
	if r == nil || r.db == nil {
		return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("ticket database is not configured")
	}
	if page < 1 || page > 1_000_000 || perPage < 1 || perPage > 100 {
		return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("invalid admin RBAC pagination")
	}
	filter := ""
	args := make([]any, 0, 3)
	if strings.TrimSpace(keyword) != "" {
		filter = " AND name LIKE ?"
		args = append(args, "%"+strings.TrimSpace(keyword)+"%")
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM roles
		WHERE guard_name = 'web'`+filter, args...).Scan(&total); err != nil {
		return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("count admin RBAC roles: %w", err)
	}
	result := newAdminRBACPage[AdminRBACRole](total, page, perPage)
	queryArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := r.db.QueryContext(ctx, `
		SELECT selected_roles.id, selected_roles.name, p.id, p.name
		FROM (
			SELECT id, name, created_at
			FROM roles
			WHERE guard_name = 'web'`+filter+`
			ORDER BY created_at DESC, id DESC
			LIMIT ? OFFSET ?
		) AS selected_roles
		LEFT JOIN role_has_permissions AS rp ON rp.role_id = selected_roles.id
		LEFT JOIN permissions AS p ON p.id = rp.permission_id AND p.guard_name = 'web'
		ORDER BY selected_roles.created_at DESC, selected_roles.id DESC, p.name, p.id`, queryArgs...)
	if err != nil {
		return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("query admin RBAC roles: %w", err)
	}
	defer rows.Close()
	byID := make(map[int64]int)
	for rows.Next() {
		var role AdminRBACRole
		var permissionID sql.NullInt64
		var permissionName sql.NullString
		if err := rows.Scan(&role.ID, &role.Name, &permissionID, &permissionName); err != nil {
			return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("scan admin RBAC role: %w", err)
		}
		index, exists := byID[role.ID]
		if !exists {
			role.Permissions = make([]AdminPermission, 0)
			index = len(result.Data)
			byID[role.ID] = index
			result.Data = append(result.Data, role)
		}
		if permissionID.Valid && permissionName.Valid {
			result.Data[index].Permissions = append(result.Data[index].Permissions, AdminPermission{
				ID: permissionID.Int64, Name: permissionName.String,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return AdminRBACPage[AdminRBACRole]{}, fmt.Errorf("read admin RBAC roles: %w", err)
	}
	return result, nil
}

func (r *TicketRepository) GetAdminRBACRole(ctx context.Context, roleID int64) (AdminRBACRole, error) {
	if r == nil || r.db == nil {
		return AdminRBACRole{}, fmt.Errorf("ticket database is not configured")
	}
	var role AdminRBACRole
	if err := r.db.QueryRowContext(ctx, `
		SELECT id, name FROM roles WHERE id = ? AND guard_name = 'web'`, roleID).
		Scan(&role.ID, &role.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminRBACRole{}, ErrAdminRBACNotFound
		}
		return AdminRBACRole{}, fmt.Errorf("load admin RBAC role: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.name
		FROM permissions AS p
		JOIN role_has_permissions AS rp ON rp.permission_id = p.id
		WHERE rp.role_id = ? AND p.guard_name = 'web'
		ORDER BY p.name, p.id`, roleID)
	if err != nil {
		return AdminRBACRole{}, fmt.Errorf("query admin RBAC role permissions: %w", err)
	}
	defer rows.Close()
	role.Permissions = make([]AdminPermission, 0)
	for rows.Next() {
		var permission AdminPermission
		if err := rows.Scan(&permission.ID, &permission.Name); err != nil {
			return AdminRBACRole{}, fmt.Errorf("scan admin RBAC role permission: %w", err)
		}
		role.Permissions = append(role.Permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return AdminRBACRole{}, fmt.Errorf("read admin RBAC role permissions: %w", err)
	}
	return role, nil
}

func (r *TicketRepository) CreateAdminRBACUser(
	ctx context.Context,
	input AdminRBACUserInput,
	actor AdminRBACActor,
) (AdminRBACUser, error) {
	if validation := validateAdminRBACUser(input, false); len(validation) > 0 {
		return AdminRBACUser{}, ErrAdminRBACValidation
	}
	if r == nil || r.db == nil {
		return AdminRBACUser{}, fmt.Errorf("ticket database is not configured")
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return AdminRBACUser{}, fmt.Errorf("hash admin RBAC user password: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminRBACUser{}, fmt.Errorf("begin admin RBAC user creation: %w", err)
	}
	defer tx.Rollback()
	roleID, err := adminRBACRoleID(ctx, tx, input.Role)
	if err != nil {
		return AdminRBACUser{}, err
	}
	now := time.Now()
	result, err := tx.ExecContext(ctx, `
		INSERT INTO users (name, email, email_verified_at, password, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), now, passwordHash, now, now)
	if err != nil {
		return AdminRBACUser{}, adminRBACWriteError("create admin RBAC user", err)
	}
	userID, err := result.LastInsertId()
	if err != nil {
		return AdminRBACUser{}, fmt.Errorf("read created admin RBAC user ID: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO model_has_roles (role_id, model_type, model_id)
		VALUES (?, ?, ?)`, roleID, userModelType, userID); err != nil {
		return AdminRBACUser{}, fmt.Errorf("assign role to admin RBAC user: %w", err)
	}
	user := AdminRBACUser{
		ID: userID, Name: strings.TrimSpace(input.Name), Email: strings.TrimSpace(input.Email),
		Roles: []AdminRBACRole{{ID: roleID, Name: strings.TrimSpace(input.Role), Permissions: []AdminPermission{}}},
	}
	if err := insertAdminRBACActivity(ctx, tx, actor, "user_created", "App\\Models\\User", userID,
		"Pengguna "+user.Name+" ("+user.Email+") dibuat oleh "+actor.Name, nil,
		map[string]string{"name": user.Name, "email": user.Email}); err != nil {
		return AdminRBACUser{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdminRBACUser{}, fmt.Errorf("commit admin RBAC user creation: %w", err)
	}
	return user, nil
}

func (r *TicketRepository) UpdateAdminRBACUser(
	ctx context.Context,
	userID int64,
	input AdminRBACUserInput,
	actor AdminRBACActor,
) (AdminRBACUser, error) {
	if validation := validateAdminRBACUser(input, true); len(validation) > 0 {
		return AdminRBACUser{}, ErrAdminRBACValidation
	}
	if r == nil || r.db == nil {
		return AdminRBACUser{}, fmt.Errorf("ticket database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminRBACUser{}, fmt.Errorf("begin admin RBAC user update: %w", err)
	}
	defer tx.Rollback()
	var oldName, oldEmail string
	if err := tx.QueryRowContext(ctx, `SELECT name, email FROM users WHERE id = ? FOR UPDATE`, userID).
		Scan(&oldName, &oldEmail); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminRBACUser{}, ErrAdminRBACNotFound
		}
		return AdminRBACUser{}, fmt.Errorf("load admin RBAC user before update: %w", err)
	}
	roleID, err := adminRBACRoleID(ctx, tx, input.Role)
	if err != nil {
		return AdminRBACUser{}, err
	}
	now := time.Now()
	profileChanged := oldName != strings.TrimSpace(input.Name) ||
		oldEmail != strings.TrimSpace(input.Email) || input.Password != ""
	if profileChanged && input.Password == "" {
		_, err = tx.ExecContext(ctx, `UPDATE users SET name = ?, email = ?, updated_at = ? WHERE id = ?`,
			strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), now, userID)
	} else if input.Password != "" {
		passwordHash, hashErr := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
		if hashErr != nil {
			return AdminRBACUser{}, fmt.Errorf("hash admin RBAC user password: %w", hashErr)
		}
		_, err = tx.ExecContext(ctx, `UPDATE users SET name = ?, email = ?, password = ?, updated_at = ? WHERE id = ?`,
			strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), passwordHash, now, userID)
	}
	if err != nil {
		return AdminRBACUser{}, adminRBACWriteError("update admin RBAC user", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM model_has_roles WHERE model_id = ? AND model_type = ?`, userID, userModelType); err != nil {
		return AdminRBACUser{}, fmt.Errorf("clear admin RBAC user roles: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO model_has_roles (role_id, model_type, model_id)
		VALUES (?, ?, ?)`, roleID, userModelType, userID); err != nil {
		return AdminRBACUser{}, fmt.Errorf("assign admin RBAC user role: %w", err)
	}
	if profileChanged {
		oldValues := map[string]string{"name": oldName, "email": oldEmail}
		newValues := map[string]string{"name": strings.TrimSpace(input.Name), "email": strings.TrimSpace(input.Email)}
		if err := insertAdminRBACActivity(ctx, tx, actor, "user_updated", "App\\Models\\User", userID,
			"Pengguna "+strings.TrimSpace(input.Name)+" diperbarui oleh "+actor.Name, oldValues, newValues); err != nil {
			return AdminRBACUser{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return AdminRBACUser{}, fmt.Errorf("commit admin RBAC user update: %w", err)
	}
	return AdminRBACUser{
		ID: userID, Name: strings.TrimSpace(input.Name), Email: strings.TrimSpace(input.Email),
		Roles: []AdminRBACRole{{ID: roleID, Name: strings.TrimSpace(input.Role), Permissions: []AdminPermission{}}},
	}, nil
}

func (r *TicketRepository) DeleteAdminRBACUser(ctx context.Context, userID int64, actor AdminRBACActor) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("ticket database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin admin RBAC user deletion: %w", err)
	}
	defer tx.Rollback()
	var name, email string
	if err := tx.QueryRowContext(ctx, `SELECT name, email FROM users WHERE id = ? FOR UPDATE`, userID).
		Scan(&name, &email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrAdminRBACNotFound
		}
		return "", fmt.Errorf("load admin RBAC user before deletion: %w", err)
	}
	if email == "admin@helpdesk.local" {
		return "", ErrAdminRBACProtected
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM model_has_roles WHERE model_id = ? AND model_type = ?`, userID, userModelType); err != nil {
		return "", fmt.Errorf("remove admin RBAC user role assignments: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM model_has_permissions WHERE model_id = ? AND model_type = ?`, userID, userModelType); err != nil {
		return "", fmt.Errorf("remove admin RBAC user permission assignments: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		return "", fmt.Errorf("delete admin RBAC user: %w", err)
	}
	if actor.UserID == userID {
		actor.UserID = 0
	}
	if err := insertAdminRBACActivity(ctx, tx, actor, "user_deleted", "App\\Models\\User", userID,
		"Pengguna "+name+" dihapus oleh "+actor.Name, map[string]string{"name": name, "email": email}, nil); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit admin RBAC user deletion: %w", err)
	}
	return name, nil
}

func (r *TicketRepository) CreateAdminRBACRole(
	ctx context.Context,
	input AdminRBACRoleInput,
	actor AdminRBACActor,
) (AdminRBACRole, error) {
	if errs := validateAdminRBACRole(input); len(errs) > 0 {
		return AdminRBACRole{}, ErrAdminRBACValidation
	}
	if r == nil || r.db == nil {
		return AdminRBACRole{}, fmt.Errorf("ticket database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminRBACRole{}, fmt.Errorf("begin admin RBAC role creation: %w", err)
	}
	defer tx.Rollback()
	permissionIDs, err := r.resolveAdminRBACPermissionIDs(ctx, tx, input.Permissions)
	if err != nil {
		return AdminRBACRole{}, err
	}
	now := time.Now()
	result, err := tx.ExecContext(ctx, `
		INSERT INTO roles (name, guard_name, created_at, updated_at)
		VALUES (?, 'web', ?, ?)`, strings.TrimSpace(input.Name), now, now)
	if err != nil {
		return AdminRBACRole{}, adminRBACWriteError("create admin RBAC role", err)
	}
	roleID, err := result.LastInsertId()
	if err != nil {
		return AdminRBACRole{}, fmt.Errorf("read created admin RBAC role ID: %w", err)
	}
	if err := syncAdminRBACRolePermissions(ctx, tx, roleID, permissionIDs); err != nil {
		return AdminRBACRole{}, err
	}
	permissions, err := adminRBACPermissions(ctx, tx, permissionIDs)
	if err != nil {
		return AdminRBACRole{}, err
	}
	role := AdminRBACRole{ID: roleID, Name: strings.TrimSpace(input.Name), Permissions: permissions}
	if err := insertAdminRBACActivity(ctx, tx, actor, "role_created", "Spatie\\Permission\\Models\\Role", roleID,
		"Role "+role.Name+" dibuat oleh "+actor.Name, nil, map[string]string{"name": role.Name}); err != nil {
		return AdminRBACRole{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdminRBACRole{}, fmt.Errorf("commit admin RBAC role creation: %w", err)
	}
	return role, nil
}

func (r *TicketRepository) UpdateAdminRBACRole(
	ctx context.Context,
	roleID int64,
	input AdminRBACRoleInput,
	actor AdminRBACActor,
) (AdminRBACRole, error) {
	if errs := validateAdminRBACRole(input); len(errs) > 0 {
		return AdminRBACRole{}, ErrAdminRBACValidation
	}
	if r == nil || r.db == nil {
		return AdminRBACRole{}, fmt.Errorf("ticket database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminRBACRole{}, fmt.Errorf("begin admin RBAC role update: %w", err)
	}
	defer tx.Rollback()
	var oldName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM roles WHERE id = ? AND guard_name = 'web' FOR UPDATE`, roleID).
		Scan(&oldName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminRBACRole{}, ErrAdminRBACNotFound
		}
		return AdminRBACRole{}, fmt.Errorf("load admin RBAC role before update: %w", err)
	}
	permissionIDs, err := r.resolveAdminRBACPermissionIDs(ctx, tx, input.Permissions)
	if err != nil {
		return AdminRBACRole{}, err
	}
	if oldName != strings.TrimSpace(input.Name) {
		_, err = tx.ExecContext(ctx, `UPDATE roles SET name = ?, updated_at = ? WHERE id = ?`,
			strings.TrimSpace(input.Name), time.Now(), roleID)
		if err != nil {
			return AdminRBACRole{}, adminRBACWriteError("update admin RBAC role", err)
		}
	}
	if err := syncAdminRBACRolePermissions(ctx, tx, roleID, permissionIDs); err != nil {
		return AdminRBACRole{}, err
	}
	if oldName != strings.TrimSpace(input.Name) {
		if err := insertAdminRBACActivity(ctx, tx, actor, "role_updated", "Spatie\\Permission\\Models\\Role", roleID,
			"Role "+strings.TrimSpace(input.Name)+" diperbarui oleh "+actor.Name,
			map[string]string{"name": oldName}, map[string]string{"name": strings.TrimSpace(input.Name)}); err != nil {
			return AdminRBACRole{}, err
		}
	}
	permissions, err := adminRBACPermissions(ctx, tx, permissionIDs)
	if err != nil {
		return AdminRBACRole{}, err
	}
	if err := tx.Commit(); err != nil {
		return AdminRBACRole{}, fmt.Errorf("commit admin RBAC role update: %w", err)
	}
	return AdminRBACRole{ID: roleID, Name: strings.TrimSpace(input.Name), Permissions: permissions}, nil
}

func (r *TicketRepository) DeleteAdminRBACRole(ctx context.Context, roleID int64, actor AdminRBACActor) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("ticket database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin admin RBAC role deletion: %w", err)
	}
	defer tx.Rollback()
	var name string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM roles WHERE id = ? AND guard_name = 'web' FOR UPDATE`, roleID).
		Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrAdminRBACNotFound
		}
		return "", fmt.Errorf("load admin RBAC role before deletion: %w", err)
	}
	if name == "Superadmin" {
		return "", ErrAdminRBACProtected
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM roles WHERE id = ?`, roleID); err != nil {
		return "", fmt.Errorf("delete admin RBAC role: %w", err)
	}
	if err := insertAdminRBACActivity(ctx, tx, actor, "role_deleted", "Spatie\\Permission\\Models\\Role", roleID,
		"Role "+name+" dihapus oleh "+actor.Name, map[string]string{"name": name}, nil); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit admin RBAC role deletion: %w", err)
	}
	return name, nil
}

var ErrAdminRBACValidation = errors.New("invalid admin RBAC input")

func ValidateAdminRBACUser(input AdminRBACUserInput, update bool) map[string]string {
	return validateAdminRBACUser(input, update)
}

func ValidateAdminRBACRole(input AdminRBACRoleInput) map[string]string {
	return validateAdminRBACRole(input)
}

func validateAdminRBACUser(input AdminRBACUserInput, update bool) map[string]string {
	errs := make(map[string]string)
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	if name == "" {
		errs["name"] = "Nama lengkap wajib diisi."
	} else if utf8.RuneCountInString(name) > 100 {
		errs["name"] = "The name field must not be greater than 100 characters."
	}
	if email == "" {
		errs["email"] = "Email wajib diisi."
	} else if utf8.RuneCountInString(email) > 150 {
		errs["email"] = "The email field must not be greater than 150 characters."
	} else if !validAdminRBACEmail(email) {
		errs["email"] = "The email field must be a valid email address."
	}
	if !update && input.Password == "" {
		errs["password"] = "Password wajib diisi."
	} else if input.Password != "" {
		length := utf8.RuneCountInString(input.Password)
		if length < 8 {
			errs["password"] = "Password minimal 8 karakter."
		} else if length > 100 {
			errs["password"] = "The password field must not be greater than 100 characters."
		} else if input.Password != input.PasswordConfirmation {
			errs["password"] = "Konfirmasi password tidak cocok."
		} else if len(input.Password) > 72 {
			errs["password"] = "Password tidak valid."
		}
	}
	if strings.TrimSpace(input.Role) == "" {
		errs["role"] = "Pilih role pengguna."
	}
	return errs
}

func validateAdminRBACRole(input AdminRBACRoleInput) map[string]string {
	errs := make(map[string]string)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		errs["name"] = "Nama role wajib diisi."
	} else if utf8.RuneCountInString(name) > 50 {
		errs["name"] = "The name field must not be greater than 50 characters."
	}
	for _, permissionID := range input.Permissions {
		if strings.TrimSpace(permissionID) == "" {
			errs["permissions"] = "Izin yang dipilih tidak valid."
			break
		}
	}
	return errs
}

func validAdminRBACEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value && strings.Contains(value, "@")
}

func adminRBACUserFilter(keyword, roleName string) (string, []any) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 3)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		conditions = append(conditions, "(u.name LIKE ? OR u.email LIKE ?)")
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}
	if roleName = strings.TrimSpace(roleName); roleName != "" {
		conditions = append(conditions, `EXISTS (
			SELECT 1 FROM model_has_roles AS filter_m
			JOIN roles AS filter_r ON filter_r.id = filter_m.role_id
			WHERE filter_m.model_id = u.id AND filter_m.model_type = ?
				AND filter_r.name = ? AND filter_r.guard_name = 'web')`)
		args = append(args, userModelType, roleName)
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func newAdminRBACPage[T any](total int64, page, perPage int) AdminRBACPage[T] {
	result := AdminRBACPage[T]{
		Data: make([]T, 0), Total: total, Page: page, LastPage: 1,
	}
	if total > 0 {
		result.LastPage = int((total + int64(perPage) - 1) / int64(perPage))
		offset := (page - 1) * perPage
		if offset < int(total) {
			from, to := offset+1, min(offset+perPage, int(total))
			result.From, result.To = &from, &to
		}
	}
	return result
}

func (r *TicketRepository) listAdminRBACUserRoles(ctx context.Context, userID int64) ([]AdminRBACRole, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT r.id, r.name
		FROM model_has_roles AS m
		JOIN roles AS r ON r.id = m.role_id
		WHERE m.model_id = ? AND m.model_type = ? AND r.guard_name = 'web'
		ORDER BY r.name, r.id`, userID, userModelType)
	if err != nil {
		return nil, fmt.Errorf("query admin RBAC user roles: %w", err)
	}
	defer rows.Close()
	roles := make([]AdminRBACRole, 0)
	for rows.Next() {
		var role AdminRBACRole
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, fmt.Errorf("scan admin RBAC user role: %w", err)
		}
		role.Permissions = make([]AdminPermission, 0)
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin RBAC user roles: %w", err)
	}
	return roles, nil
}

func adminRBACRoleID(
	ctx context.Context,
	queryer interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	},
	name string,
) (int64, error) {
	var id int64
	err := queryer.QueryRowContext(ctx, `
		SELECT id FROM roles WHERE name = ? AND guard_name = 'web' LIMIT 1`,
		strings.TrimSpace(name)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrAdminRBACValidation
	}
	if err != nil {
		return 0, fmt.Errorf("load admin RBAC role ID: %w", err)
	}
	return id, nil
}

func (r *TicketRepository) resolveAdminRBACPermissionIDs(
	ctx context.Context,
	tx *sql.Tx,
	values []string,
) ([]int64, error) {
	ids := make([]int64, 0, len(values))
	seen := make(map[int64]struct{}, len(values))
	for _, value := range values {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			return nil, ErrAdminRBACValidation
		}
		if _, exists := seen[id]; exists {
			continue
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM permissions WHERE id = ? AND guard_name = 'web')`, id).
			Scan(&exists); err != nil {
			return nil, fmt.Errorf("validate admin RBAC permission: %w", err)
		}
		if !exists {
			return nil, ErrAdminRBACValidation
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func syncAdminRBACRolePermissions(ctx context.Context, tx *sql.Tx, roleID int64, permissionIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM role_has_permissions WHERE role_id = ?`, roleID); err != nil {
		return fmt.Errorf("clear admin RBAC role permissions: %w", err)
	}
	for _, permissionID := range permissionIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO role_has_permissions (permission_id, role_id) VALUES (?, ?)`,
			permissionID, roleID); err != nil {
			return fmt.Errorf("assign admin RBAC role permission: %w", err)
		}
	}
	return nil
}

func adminRBACPermissions(
	ctx context.Context,
	queryer interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	},
	ids []int64,
) ([]AdminPermission, error) {
	permissions := make([]AdminPermission, 0, len(ids))
	if len(ids) == 0 {
		return permissions, nil
	}
	query := `SELECT id, name FROM permissions WHERE guard_name = 'web' AND id IN (` +
		strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") + `) ORDER BY name, id`
	args := make([]any, len(ids))
	for index, id := range ids {
		args[index] = id
	}
	rows, err := queryer.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query admin RBAC permissions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var permission AdminPermission
		if err := rows.Scan(&permission.ID, &permission.Name); err != nil {
			return nil, fmt.Errorf("scan admin RBAC permission: %w", err)
		}
		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin RBAC permissions: %w", err)
	}
	return permissions, nil
}

func insertAdminRBACActivity(
	ctx context.Context,
	tx *sql.Tx,
	actor AdminRBACActor,
	action, subjectType string,
	subjectID int64,
	description string,
	oldValues, newValues any,
) error {
	var oldJSON, newJSON any
	if oldValues != nil {
		encoded, err := json.Marshal(oldValues)
		if err != nil {
			return fmt.Errorf("encode admin RBAC old activity values: %w", err)
		}
		oldJSON = encoded
	}
	if newValues != nil {
		encoded, err := json.Marshal(newValues)
		if err != nil {
			return fmt.Errorf("encode admin RBAC new activity values: %w", err)
		}
		newJSON = encoded
	}
	now := time.Now()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO activity_logs (
			user_id, action, subject_type, subject_id, description,
			old_values, new_values, ip_address, user_agent, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullableAdminRBACActorID(actor.UserID), action, subjectType, subjectID, description,
		oldJSON, newJSON, actor.IPAddress, actor.UserAgent, now, now)
	if err != nil {
		return fmt.Errorf("write admin RBAC activity log: %w", err)
	}
	return nil
}

func nullableAdminRBACActorID(userID int64) any {
	if userID < 1 {
		return nil
	}
	return userID
}

func adminRBACWriteError(operation string, err error) error {
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
		return fmt.Errorf("%w: %s", ErrAdminRBACConflict, operation)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
