package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type passwordResetAuthStoreStub struct {
	authStoreStub
	createToken func(context.Context, string, time.Time, time.Duration) (string, error)
	reset       func(context.Context, string, string, string, time.Time, time.Duration) error
}

func (s passwordResetAuthStoreStub) CreatePasswordResetToken(
	ctx context.Context,
	email string,
	now time.Time,
	throttle time.Duration,
) (string, error) {
	return s.createToken(ctx, email, now, throttle)
}

func (s passwordResetAuthStoreStub) ResetPassword(
	ctx context.Context,
	email, token, password string,
	now time.Time,
	expiry time.Duration,
) error {
	return s.reset(ctx, email, token, password, now, expiry)
}

type passwordResetMailerStub struct {
	send func(context.Context, string, string) error
}

func (s passwordResetMailerStub) SendPasswordReset(ctx context.Context, recipient, link string) error {
	return s.send(ctx, recipient, link)
}

func TestPasswordResetRequestRequiresInternalAPIKeyAndSendsResetLinkEmail(t *testing.T) {
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		createToken: func(_ context.Context, email string, _ time.Time, throttle time.Duration) (string, error) {
			if email != "admin@example.test" || throttle != time.Minute {
				t.Fatalf("CreatePasswordResetToken(%q, %v) received unexpected input", email, throttle)
			}
			return "generated-reset-token", nil
		},
	}
	var sentRecipient, sentLink string
	mailer := passwordResetMailerStub{
		send: func(_ context.Context, recipient, link string) error {
			sentRecipient = recipient
			sentLink = link
			return nil
		},
	}
	router := NewRouterWithAuthProofEventPublisherAndPasswordResetMailer(
		nil, "internal-key", users, newTestSessionStore(t), nil, AuthConfig{
			PasswordResetURL: "https://helpdesk.example.test",
		}, nil, mailer,
	)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/request",
		strings.NewReader(`{"email":"admin@example.test"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing key status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/request",
		strings.NewReader(`{"email":"admin@example.test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	request.RemoteAddr = "192.0.2.5:8080"
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("request status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode request response: %v", err)
	}
	if body["status"] != "sent" || body["token"] != nil {
		t.Fatalf("reset response = %#v, want status=sent without exposing token", body)
	}
	wantLink := "https://helpdesk.example.test/reset-password/generated-reset-token?email=admin%40example.test"
	if sentRecipient != "admin@example.test" || sentLink != wantLink {
		t.Fatalf("mailer received (%q, %q), want (%q, %q)", sentRecipient, sentLink, "admin@example.test", wantLink)
	}
}

func TestPasswordResetRequestUsesSameResponseForUnknownAccountWithoutSendingMail(t *testing.T) {
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		createToken: func(context.Context, string, time.Time, time.Duration) (string, error) {
			return "", nil
		},
	}
	mailerCalled := false
	mailer := passwordResetMailerStub{
		send: func(context.Context, string, string) error {
			mailerCalled = true
			return nil
		},
	}
	router := NewRouterWithAuthProofEventPublisherAndPasswordResetMailer(
		nil, "internal-key", users, newTestSessionStore(t), nil, AuthConfig{
			PasswordResetURL: "https://helpdesk.example.test",
		}, nil, mailer,
	)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/request",
		strings.NewReader(`{"email":"missing@example.test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"status":"sent"}` {
		t.Fatalf("unknown account response = %d %q", response.Code, response.Body.String())
	}
	if mailerCalled {
		t.Fatal("password reset mailer called for unknown account")
	}
}

func TestPasswordResetRequestReturnsServiceUnavailableWhenMailFails(t *testing.T) {
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		createToken: func(context.Context, string, time.Time, time.Duration) (string, error) {
			return "generated-reset-token", nil
		},
	}
	mailer := passwordResetMailerStub{
		send: func(context.Context, string, string) error {
			return errors.New("smtp connection refused")
		},
	}
	router := NewRouterWithAuthProofEventPublisherAndPasswordResetMailer(
		nil, "internal-key", users, newTestSessionStore(t), nil, AuthConfig{
			PasswordResetURL: "https://helpdesk.example.test",
		}, nil, mailer,
	)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/request",
		strings.NewReader(`{"email":"admin@example.test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("mail failure status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestPasswordResetUpdatesPasswordOnlyAfterValidatingInput(t *testing.T) {
	var receivedEmail, receivedToken, receivedPassword string
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		reset: func(_ context.Context, email, token, password string, _ time.Time, expiry time.Duration) error {
			receivedEmail, receivedToken, receivedPassword = email, token, password
			if expiry != time.Hour {
				t.Fatalf("token expiry = %v, want 1h", expiry)
			}
			return nil
		},
	}
	router := NewRouterWithAuth(nil, "internal-key", users, newTestSessionStore(t), AuthConfig{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/reset", strings.NewReader(
		`{"email":"admin@example.test","token":"reset-token","password":"new-password","password_confirmation":"new-password"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("reset status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if receivedEmail != "admin@example.test" || receivedToken != "reset-token" || receivedPassword != "new-password" {
		t.Fatalf("reset input = %q, %q, %q", receivedEmail, receivedToken, receivedPassword)
	}
}

func TestPasswordResetMapsInvalidTokenToEmailValidationError(t *testing.T) {
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		reset: func(context.Context, string, string, string, time.Time, time.Duration) error {
			return repository.ErrInvalidPasswordResetToken
		},
	}
	router := NewRouterWithAuth(nil, "internal-key", users, newTestSessionStore(t), AuthConfig{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/reset", strings.NewReader(
		`{"email":"admin@example.test","token":"invalid","password":"new-password","password_confirmation":"new-password"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"email"`) {
		t.Fatalf("invalid token response = %d %s", response.Code, response.Body.String())
	}
}

func TestPasswordResetValidatesComplexityWhenRequired(t *testing.T) {
	input := passwordResetRequest{
		Email:                "admin@example.test",
		Token:                "reset-token",
		Password:             "alllowercase123",
		PasswordConfirmation: "alllowercase123",
	}
	validation := validatePasswordReset(input, AuthConfig{
		PasswordMinimumLength:  12,
		RequireComplexPassword: true,
	})
	if validation["password"] == "" {
		t.Fatal("password validation accepted a password missing required character classes")
	}
	input.Password = "Strong-Password123"
	input.PasswordConfirmation = input.Password
	if validation := validatePasswordReset(input, AuthConfig{
		PasswordMinimumLength:  12,
		RequireComplexPassword: true,
	}); len(validation) != 0 {
		t.Fatalf("valid complex password errors = %#v", validation)
	}
}

func TestPasswordResetStoreFailureIsNotReportedAsSuccess(t *testing.T) {
	storeErr := errors.New("database unavailable")
	users := passwordResetAuthStoreStub{
		authStoreStub: authStoreStub{},
		createToken: func(context.Context, string, time.Time, time.Duration) (string, error) {
			return "", storeErr
		},
	}
	router := NewRouterWithAuth(nil, "internal-key", users, newTestSessionStore(t), AuthConfig{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset/request",
		strings.NewReader(`{"email":"admin@example.test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer internal-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("store error status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
