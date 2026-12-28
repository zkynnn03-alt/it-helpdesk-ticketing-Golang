package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"
)

func TestCreatePasswordResetTokenStoresHashedTokenAndEnforcesThrottle(t *testing.T) {
	now := time.Date(2026, time.November, 25, 4, 0, 0, 0, time.UTC)

	t.Run("stores new token", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("create SQL mock: %v", err)
		}
		defer db.Close()

		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT email\s+FROM users\s+WHERE LOWER\(email\) = \?\s+LIMIT 1\s+FOR UPDATE`).
			WithArgs("admin@example.test").
			WillReturnRows(sqlmock.NewRows([]string{"email"}).AddRow("Admin@Example.test"))
		mock.ExpectQuery(`SELECT created_at\s+FROM password_reset_tokens\s+WHERE email = \?\s+FOR UPDATE`).
			WithArgs("Admin@Example.test").
			WillReturnRows(sqlmock.NewRows([]string{"created_at"}))
		mock.ExpectExec(`INSERT INTO password_reset_tokens \(email, token, created_at\)\s+VALUES \(\?, \?, \?\)\s+ON DUPLICATE KEY UPDATE token = \?, created_at = \?`).
			WithArgs("Admin@Example.test", sqlmock.AnyArg(), now, sqlmock.AnyArg(), now).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		token, err := NewAuthenticationRepository(db).CreatePasswordResetToken(
			context.Background(), " admin@example.test ", now, time.Minute,
		)
		if err != nil {
			t.Fatalf("CreatePasswordResetToken() error = %v", err)
		}
		if len(token) != 43 {
			t.Fatalf("token length = %d, want 43", len(token))
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("SQL expectations: %v", err)
		}
	})

	t.Run("throttles recent token without replacing it", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("create SQL mock: %v", err)
		}
		defer db.Close()

		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT email\s+FROM users\s+WHERE LOWER\(email\) = \?\s+LIMIT 1\s+FOR UPDATE`).
			WithArgs("admin@example.test").
			WillReturnRows(sqlmock.NewRows([]string{"email"}).AddRow("admin@example.test"))
		mock.ExpectQuery(`SELECT created_at\s+FROM password_reset_tokens\s+WHERE email = \?\s+FOR UPDATE`).
			WithArgs("admin@example.test").
			WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(now.Add(-30 * time.Second)))
		mock.ExpectRollback()

		token, err := NewAuthenticationRepository(db).CreatePasswordResetToken(
			context.Background(), "admin@example.test", now, time.Minute,
		)
		if err != nil {
			t.Fatalf("CreatePasswordResetToken() error = %v", err)
		}
		if token != "" {
			t.Fatalf("throttled token = %q, want empty", token)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("SQL expectations: %v", err)
		}
	})

	t.Run("does not reveal unknown email through a token", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("create SQL mock: %v", err)
		}
		defer db.Close()

		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT email\s+FROM users\s+WHERE LOWER\(email\) = \?\s+LIMIT 1\s+FOR UPDATE`).
			WithArgs("missing@example.test").
			WillReturnRows(sqlmock.NewRows([]string{"email"}))
		mock.ExpectRollback()

		token, err := NewAuthenticationRepository(db).CreatePasswordResetToken(
			context.Background(), "missing@example.test", now, time.Minute,
		)
		if err != nil {
			t.Fatalf("CreatePasswordResetToken() error = %v", err)
		}
		if token != "" {
			t.Fatalf("unknown email token = %q, want empty", token)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("SQL expectations: %v", err)
		}
	})
}

func TestResetPasswordConsumesValidTokenTransactionally(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, time.November, 25, 4, 0, 0, 0, time.UTC)
	token := "valid-reset-token"
	hashedToken, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash reset token fixture: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT token, created_at\s+FROM password_reset_tokens\s+WHERE LOWER\(email\) = \?\s+FOR UPDATE`).
		WithArgs("admin@example.test").
		WillReturnRows(sqlmock.NewRows([]string{"token", "created_at"}).
			AddRow(hashedToken, now.Add(-time.Minute)))
	mock.ExpectExec(`UPDATE users SET password = \?, updated_at = \?\s+WHERE LOWER\(email\) = \?`).
		WithArgs(sqlmock.AnyArg(), now, "admin@example.test").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM password_reset_tokens\s+WHERE LOWER\(email\) = \?`).
		WithArgs("admin@example.test").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = NewAuthenticationRepository(db).ResetPassword(
		context.Background(), "Admin@Example.test", token, "new-password", now, time.Hour,
	)
	if err != nil {
		t.Fatalf("ResetPassword() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}

func TestResetPasswordRejectsExpiredTokenAndRollsBack(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, time.November, 25, 4, 0, 0, 0, time.UTC)
	hashedToken, err := bcrypt.GenerateFromPassword([]byte("valid-reset-token"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash reset token fixture: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT token, created_at\s+FROM password_reset_tokens\s+WHERE LOWER\(email\) = \?\s+FOR UPDATE`).
		WithArgs("admin@example.test").
		WillReturnRows(sqlmock.NewRows([]string{"token", "created_at"}).
			AddRow(hashedToken, now.Add(-2*time.Hour)))
	mock.ExpectRollback()

	err = NewAuthenticationRepository(db).ResetPassword(
		context.Background(), "admin@example.test", "valid-reset-token", "new-password", now, time.Hour,
	)
	if !errors.Is(err, ErrInvalidPasswordResetToken) {
		t.Fatalf("ResetPassword() error = %v, want invalid/expired token", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL expectations: %v", err)
	}
}
