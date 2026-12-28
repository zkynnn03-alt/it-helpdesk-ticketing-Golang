package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrInvalidPasswordResetToken = errors.New("invalid or expired password reset token")

const userModelType = `App\Models\User`

type AuthenticatedUser struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

type AuthenticationRepository struct {
	db *sql.DB
}

func NewAuthenticationRepository(db *sql.DB) *AuthenticationRepository {
	return &AuthenticationRepository{db: db}
}

func (r *AuthenticationRepository) Authenticate(ctx context.Context, email, password string) (AuthenticatedUser, error) {
	if r == nil || r.db == nil {
		return AuthenticatedUser{}, fmt.Errorf("authentication database is not configured")
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return AuthenticatedUser{}, ErrInvalidCredentials
	}

	var user AuthenticatedUser
	var passwordHash string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, email, password
		FROM users
		WHERE LOWER(email) = ?
		LIMIT 1`, email).Scan(&user.ID, &user.Name, &user.Email, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthenticatedUser{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthenticatedUser{}, fmt.Errorf("load user for authentication: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return AuthenticatedUser{}, ErrInvalidCredentials
	}
	if err := r.loadRolesAndPermissions(ctx, &user); err != nil {
		return AuthenticatedUser{}, err
	}
	return user, nil
}

func (r *AuthenticationRepository) GetUser(ctx context.Context, userID int64) (AuthenticatedUser, error) {
	if r == nil || r.db == nil {
		return AuthenticatedUser{}, fmt.Errorf("authentication database is not configured")
	}
	if userID < 1 {
		return AuthenticatedUser{}, ErrInvalidCredentials
	}

	var user AuthenticatedUser
	if err := r.db.QueryRowContext(ctx, `
		SELECT id, name, email
		FROM users
		WHERE id = ?
		LIMIT 1`, userID).Scan(&user.ID, &user.Name, &user.Email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AuthenticatedUser{}, ErrInvalidCredentials
		}
		return AuthenticatedUser{}, fmt.Errorf("load authenticated user: %w", err)
	}
	if err := r.loadRolesAndPermissions(ctx, &user); err != nil {
		return AuthenticatedUser{}, err
	}
	return user, nil
}

func (r *AuthenticationRepository) CreatePasswordResetToken(
	ctx context.Context,
	email string,
	now time.Time,
	throttle time.Duration,
) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("authentication database is not configured")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", fmt.Errorf("password reset email is empty")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin password reset token creation: %w", err)
	}
	defer tx.Rollback()

	var canonicalEmail string
	if err := tx.QueryRowContext(ctx, `
		SELECT email
		FROM users
		WHERE LOWER(email) = ?
		LIMIT 1
		FOR UPDATE`, email).Scan(&canonicalEmail); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("find password reset account: %w", err)
	}

	var createdAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT created_at
		FROM password_reset_tokens
		WHERE email = ?
		FOR UPDATE`, canonicalEmail).Scan(&createdAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("load previous password reset token: %w", err)
	}
	if createdAt.Valid && now.Sub(createdAt.Time) < throttle {
		return "", nil
	}

	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return "", fmt.Errorf("generate password reset token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	hashedToken, err := bcrypt.GenerateFromPassword([]byte(token), 12)
	if err != nil {
		return "", fmt.Errorf("hash password reset token: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO password_reset_tokens (email, token, created_at)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE token = ?, created_at = ?`,
		canonicalEmail, hashedToken, now, hashedToken, now)
	if err != nil {
		return "", fmt.Errorf("store password reset token: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit password reset token creation: %w", err)
	}
	return token, nil
}

func (r *AuthenticationRepository) ResetPassword(
	ctx context.Context,
	email, token, password string,
	now time.Time,
	expiry time.Duration,
) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("authentication database is not configured")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || token == "" || password == "" {
		return ErrInvalidPasswordResetToken
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password reset: %w", err)
	}
	defer tx.Rollback()

	var hashedToken string
	var createdAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT token, created_at
		FROM password_reset_tokens
		WHERE LOWER(email) = ?
		FOR UPDATE`, email).Scan(&hashedToken, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidPasswordResetToken
	}
	if err != nil {
		return fmt.Errorf("load password reset token: %w", err)
	}
	if !createdAt.Valid || now.Sub(createdAt.Time) > expiry ||
		bcrypt.CompareHashAndPassword([]byte(hashedToken), []byte(token)) != nil {
		return ErrInvalidPasswordResetToken
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return fmt.Errorf("hash reset password: %w", err)
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE users SET password = ?, updated_at = ?
		WHERE LOWER(email) = ?`, passwordHash, now, email)
	if err != nil {
		return fmt.Errorf("update reset password: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check reset password update: %w", err)
	}
	if affected != 1 {
		return ErrInvalidPasswordResetToken
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM password_reset_tokens
		WHERE LOWER(email) = ?`, email); err != nil {
		return fmt.Errorf("delete used password reset token: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset: %w", err)
	}
	return nil
}

func (r *AuthenticationRepository) loadRolesAndPermissions(ctx context.Context, user *AuthenticatedUser) error {
	roleRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT roles.name
		FROM roles
		JOIN model_has_roles ON model_has_roles.role_id = roles.id
		WHERE model_has_roles.model_id = ?
			AND model_has_roles.model_type = ?
			AND roles.guard_name = 'web'
		ORDER BY roles.name`, user.ID, userModelType)
	if err != nil {
		return fmt.Errorf("query user roles: %w", err)
	}
	user.Roles = make([]string, 0)
	for roleRows.Next() {
		var role string
		if err := roleRows.Scan(&role); err != nil {
			_ = roleRows.Close()
			return fmt.Errorf("scan user role: %w", err)
		}
		user.Roles = append(user.Roles, role)
	}
	if err := roleRows.Err(); err != nil {
		_ = roleRows.Close()
		return fmt.Errorf("read user roles: %w", err)
	}
	if err := roleRows.Close(); err != nil {
		return fmt.Errorf("close user role rows: %w", err)
	}

	permissionRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT permissions.name
		FROM permissions
		WHERE permissions.guard_name = 'web'
			AND (
				EXISTS (
					SELECT 1
					FROM model_has_permissions
					WHERE model_has_permissions.permission_id = permissions.id
						AND model_has_permissions.model_id = ?
						AND model_has_permissions.model_type = ?
				)
				OR EXISTS (
					SELECT 1
					FROM role_has_permissions
					JOIN model_has_roles ON model_has_roles.role_id = role_has_permissions.role_id
					JOIN roles ON roles.id = model_has_roles.role_id
					WHERE role_has_permissions.permission_id = permissions.id
						AND model_has_roles.model_id = ?
						AND model_has_roles.model_type = ?
						AND roles.guard_name = 'web'
				)
			)
		ORDER BY permissions.name`,
		user.ID, userModelType, user.ID, userModelType,
	)
	if err != nil {
		return fmt.Errorf("query user permissions: %w", err)
	}
	defer permissionRows.Close()

	user.Permissions = make([]string, 0)
	for permissionRows.Next() {
		var permission string
		if err := permissionRows.Scan(&permission); err != nil {
			return fmt.Errorf("scan user permission: %w", err)
		}
		user.Permissions = append(user.Permissions, permission)
	}
	if err := permissionRows.Err(); err != nil {
		return fmt.Errorf("read user permissions: %w", err)
	}
	return nil
}
