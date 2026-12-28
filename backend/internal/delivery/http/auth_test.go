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

	sessionauth "it-helpdesk-ticketing-golang/backend/internal/auth"
	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type authStoreStub struct {
	authenticate func(context.Context, string, string) (repository.AuthenticatedUser, error)
	getUser      func(context.Context, int64) (repository.AuthenticatedUser, error)
}

func (s authStoreStub) Authenticate(ctx context.Context, email, password string) (repository.AuthenticatedUser, error) {
	return s.authenticate(ctx, email, password)
}

func (s authStoreStub) GetUser(ctx context.Context, userID int64) (repository.AuthenticatedUser, error) {
	return s.getUser(ctx, userID)
}

func TestAuthenticationLoginSessionAndLogout(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "IT Admin",
		Email:       "admin@example.test",
		Roles:       []string{"Superadmin"},
		Permissions: []string{"manage users"},
	}
	users := authStoreStub{
		authenticate: func(_ context.Context, email, password string) (repository.AuthenticatedUser, error) {
			if email != "admin@example.test" || password != "test-password" {
				t.Fatalf("Authenticate(%q, %q) received unexpected credentials", email, password)
			}
			return user, nil
		},
		getUser: func(_ context.Context, userID int64) (repository.AuthenticatedUser, error) {
			if userID != user.ID {
				t.Fatalf("GetUser(%d), want %d", userID, user.ID)
			}
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	router := NewRouterWithAuth(nil, "", users, sessions, AuthConfig{
		CookieSecure:            true,
		SessionLifetime:         2 * time.Hour,
		RememberSessionLifetime: 30 * 24 * time.Hour,
	})

	loginRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(
		`{"email":" ADMIN@example.test ","password":"test-password","remember":true}`,
	))
	loginRequest.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, loginRequest)

	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body=%s", loginResponse.Code, http.StatusOK, loginResponse.Body.String())
	}
	cookie := loginResponse.Result().Cookies()
	if len(cookie) != 1 {
		t.Fatalf("login cookies = %d, want 1", len(cookie))
	}
	sessionCookie := cookie[0]
	if sessionCookie.Name != sessionCookieName ||
		!sessionCookie.HttpOnly ||
		!sessionCookie.Secure ||
		sessionCookie.SameSite != http.SameSiteLaxMode ||
		sessionCookie.MaxAge != int((30*24*time.Hour)/time.Second) {
		t.Fatalf("session cookie is missing expected security/lifetime attributes: %#v", sessionCookie)
	}

	var loginBody authResponse
	if err := json.Unmarshal(loginResponse.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginBody.User.ID != user.ID || loginBody.CSRFToken == "" {
		t.Fatalf("login response does not contain authenticated user and CSRF token: %#v", loginBody)
	}

	sessionRequest := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	sessionRequest.AddCookie(sessionCookie)
	sessionResponse := httptest.NewRecorder()
	router.ServeHTTP(sessionResponse, sessionRequest)
	if sessionResponse.Code != http.StatusOK {
		t.Fatalf("session status = %d, want %d; body=%s", sessionResponse.Code, http.StatusOK, sessionResponse.Body.String())
	}

	logoutRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutRequest.AddCookie(sessionCookie)
	logoutResponse := httptest.NewRecorder()
	router.ServeHTTP(logoutResponse, logoutRequest)
	if logoutResponse.Code != http.StatusForbidden {
		t.Fatalf("logout without CSRF status = %d, want %d", logoutResponse.Code, http.StatusForbidden)
	}

	logoutRequest = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutRequest.AddCookie(sessionCookie)
	logoutRequest.Header.Set("X-CSRF-Token", loginBody.CSRFToken)
	logoutResponse = httptest.NewRecorder()
	router.ServeHTTP(logoutResponse, logoutRequest)
	if logoutResponse.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d; body=%s", logoutResponse.Code, http.StatusNoContent, logoutResponse.Body.String())
	}

	sessionRequest = httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	sessionRequest.AddCookie(sessionCookie)
	sessionResponse = httptest.NewRecorder()
	router.ServeHTTP(sessionResponse, sessionRequest)
	if sessionResponse.Code != http.StatusUnauthorized {
		t.Fatalf("session after logout status = %d, want %d", sessionResponse.Code, http.StatusUnauthorized)
	}
}

func TestAuthenticationRejectsInvalidCredentialsAndLimitsAttempts(t *testing.T) {
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(context.Context, int64) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, errors.New("unexpected user lookup")
		},
	}
	router := NewRouterWithAuth(nil, "", users, newTestSessionStore(t), AuthConfig{
		SessionLifetime:         time.Hour,
		RememberSessionLifetime: 24 * time.Hour,
	})

	for attempt := 1; attempt <= 5; attempt++ {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"email":"admin@example.test","password":"wrong"}`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusUnprocessableEntity {
			t.Fatalf("failed login attempt %d status = %d, want %d", attempt, response.Code, http.StatusUnprocessableEntity)
		}
		if attempt == 1 && !strings.Contains(response.Body.String(), `"password":"Password yang dimasukkan salah."`) {
			t.Fatalf("failed login body = %s, want password error message", response.Body.String())
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"email":"admin@example.test","password":"wrong"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth failed login status = %d, want %d", response.Code, http.StatusTooManyRequests)
	}
	if response.Header().Get("Retry-After") != "60" {
		t.Fatalf("Retry-After = %q, want 60", response.Header().Get("Retry-After"))
	}
}

func TestAdminTicketEndpointsAcceptGoSessionsAndUseTrustedActor(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "IT Staff",
		Roles:       []string{"IT Staff"},
		Permissions: []string{"view tickets", "edit tickets"},
	}
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(_ context.Context, userID int64) (repository.AuthenticatedUser, error) {
			if userID != user.ID {
				t.Fatalf("GetUser(%d), want %d", userID, user.ID)
			}
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	token, session, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var received repository.UpdateAdminTicketInput
	router := NewRouterWithAuth(ticketStoreStub{
		adminList: func(context.Context, map[string]string, int, int) (repository.AdminTicketPage, error) {
			return repository.AdminTicketPage{Data: []repository.AdminTicket{}}, nil
		},
		adminUpdate: func(_ context.Context, ticketID int64, input repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			if ticketID != 17 {
				t.Fatalf("ticket ID = %d, want 17", ticketID)
			}
			received = input
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261123-0001"}, nil
		},
	}, "transitional-key", users, sessions, AuthConfig{
		SessionLifetime:         time.Hour,
		RememberSessionLifetime: 24 * time.Hour,
	})

	missingKeyRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets", nil)
	missingKeyRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	missingKeyResponse := httptest.NewRecorder()
	router.ServeHTTP(missingKeyResponse, missingKeyRequest)
	if missingKeyResponse.Code != http.StatusUnauthorized {
		t.Fatalf("missing internal key status = %d, want %d", missingKeyResponse.Code, http.StatusUnauthorized)
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets", nil)
	listRequest.Header.Set("Authorization", "Bearer transitional-key")
	listRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("session ticket list status = %d, want %d; body=%s", listResponse.Code, http.StatusOK, listResponse.Body.String())
	}

	updateBody := `{
		"actor_id":999,
		"actor_name":"spoofed",
		"actor_type":"Superadmin",
		"status_id":2,
		"lock_minutes":30
	}`
	updateRequest := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tickets/17", strings.NewReader(updateBody))
	updateRequest.Header.Set("Authorization", "Bearer transitional-key")
	updateRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	updateRequest.Header.Set("Content-Type", "application/json")
	updateRequest.Header.Set("X-CSRF-Token", session.CSRFToken)
	updateRequest.Header.Set("User-Agent", "session-test")
	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("session ticket update status = %d, want %d; body=%s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}
	if received.ActorID != user.ID || received.ActorName != user.Name || received.ActorType != "IT Staff" {
		t.Fatalf("ticket update trusted actor = %#v, want user from Go session", received)
	}
	if received.IPAddress != "192.0.2.1" || received.UserAgent != "session-test" {
		t.Fatalf("ticket update request metadata = %#v", received)
	}

	forbiddenRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/17/take-over", strings.NewReader(`{}`))
	forbiddenRequest.Header.Set("Authorization", "Bearer transitional-key")
	forbiddenRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	forbiddenRequest.Header.Set("X-CSRF-Token", session.CSRFToken)
	forbiddenResponse := httptest.NewRecorder()
	router.ServeHTTP(forbiddenResponse, forbiddenRequest)
	if forbiddenResponse.Code != http.StatusForbidden {
		t.Fatalf("IT Staff take-over status = %d, want %d", forbiddenResponse.Code, http.StatusForbidden)
	}

	unauthenticatedRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets", nil)
	unauthenticatedRequest.Header.Set("Authorization", "Bearer transitional-key")
	unauthenticatedResponse := httptest.NewRecorder()
	router.ServeHTTP(unauthenticatedResponse, unauthenticatedRequest)
	if unauthenticatedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated ticket list status = %d, want %d", unauthenticatedResponse.Code, http.StatusUnauthorized)
	}
}

func TestCreateAdminTicketUsesAuthenticatedActorAndRequiresCSRF(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "IT Staff",
		Roles:       []string{"IT Staff"},
		Permissions: []string{"edit tickets"},
	}
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(_ context.Context, userID int64) (repository.AuthenticatedUser, error) {
			if userID != user.ID {
				t.Fatalf("GetUser(%d), want %d", userID, user.ID)
			}
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	token, session, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var received repository.CreateAdminTicketInput
	router := NewRouterWithAuth(ticketStoreStub{
		adminCreate: func(_ context.Context, input repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error) {
			received = input
			return repository.AdminTicketCreateResult{ID: 73, TicketNumber: "TKT-20261123-0002"}, nil
		},
	}, "", users, sessions, AuthConfig{
		SessionLifetime:         time.Hour,
		RememberSessionLifetime: 24 * time.Hour,
	})
	bodyBytes, err := json.Marshal(repository.CreateAdminTicketInput{
		ActorID: 999, ActorName: "spoofed", ActorType: "Superadmin",
		ReporterName: "Reporter", ReporterDepartment: "Finance",
		Title: "Laptop problem", Description: strings.Repeat("😀", 5000), CategoryID: 3,
	})
	if err != nil {
		t.Fatalf("marshal create input: %v", err)
	}
	body := string(bodyBytes)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets", strings.NewReader(body))
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("create ticket without CSRF status = %d, want %d", response.Code, http.StatusForbidden)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets", strings.NewReader(body))
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-CSRF-Token", session.CSRFToken)
	request.Header.Set("User-Agent", "create-test")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create ticket status = %d, want %d; body=%s", response.Code, http.StatusCreated, response.Body.String())
	}
	if received.ActorID != user.ID || received.ActorName != user.Name || received.ActorType != "IT Staff" {
		t.Fatalf("create ticket trusted actor = %#v, want user from Go session", received)
	}
	if received.IPAddress != "192.0.2.1" || received.UserAgent != "create-test" {
		t.Fatalf("create ticket request metadata = %#v", received)
	}
	if !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261123-0002"`) {
		t.Fatalf("create ticket response = %q, missing created ticket number", response.Body.String())
	}
}

func TestGetAdminTicketUsesGoSessionIdentity(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "IT Staff",
		Roles:       []string{"IT Staff"},
		Permissions: []string{"view tickets"},
	}
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(_ context.Context, userID int64) (repository.AuthenticatedUser, error) {
			if userID != user.ID {
				t.Fatalf("GetUser(%d), want %d", userID, user.ID)
			}
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	token, _, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	router := NewRouterWithAuth(ticketStoreStub{
		adminGet: func(_ context.Context, ticketID int64, authenticated repository.AuthenticatedUser) (repository.AdminTicketDetail, error) {
			if ticketID != 17 || authenticated.ID != user.ID || !userHasAnyRole(authenticated, "IT Staff") {
				t.Fatalf("GetAdminTicket(%d, %#v) received unexpected identity", ticketID, authenticated)
			}
			return repository.AdminTicketDetail{
				Ticket:      repository.AdminTicketDetailTicket{ID: ticketID, TicketNumber: "TKT-20261123-0001"},
				Priorities:  []repository.AdminTicketPriority{},
				Statuses:    []repository.AdminTicketStatus{},
				Departments: []repository.AdminTicketDepartment{},
				PICUsers:    []repository.AdminTicketPIC{},
				Lock:        repository.AdminTicketLock{LockMinutes: 30},
			}, nil
		},
	}, "", users, sessions, AuthConfig{
		SessionLifetime:         time.Hour,
		RememberSessionLifetime: 24 * time.Hour,
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets/17", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("admin ticket detail status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{`"ticket_number":"TKT-20261123-0001"`, `"picUsers":[]`, `"lock_minutes":30`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("admin ticket detail body %q does not contain %q", response.Body.String(), field)
		}
	}
}

func TestInternalAdminAPIKeyDoesNotReplaceGoSessionAndPermission(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "Budi",
		Email:       "budi@example.test",
		Permissions: []string{"view tickets"},
	}
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(_ context.Context, userID int64) (repository.AuthenticatedUser, error) {
			if userID != user.ID {
				t.Fatalf("GetUser(%d), want %d", userID, user.ID)
			}
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	token, _, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	router := NewRouterWithAuth(ticketStoreStub{
		dashboard: func(context.Context) (repository.AdminDashboard, error) {
			return repository.AdminDashboard{}, nil
		},
	}, "transitional-key", users, sessions, AuthConfig{SessionLifetime: time.Hour})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	request.Header.Set("Authorization", "Bearer transitional-key")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("API-key-only status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	request.Header.Set("Authorization", "Bearer transitional-key")
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("session and permission status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
}

func TestAdminAPIRejectsSessionWithoutRequiredPermission(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "Budi",
		Email:       "budi@example.test",
		Permissions: []string{"view reports"},
	}
	users := authStoreStub{
		authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
			return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
		},
		getUser: func(context.Context, int64) (repository.AuthenticatedUser, error) {
			return user, nil
		},
	}
	sessions := newTestSessionStore(t)
	token, _, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	called := false
	router := NewRouterWithAuth(ticketStoreStub{
		dashboard: func(context.Context) (repository.AdminDashboard, error) {
			called = true
			return repository.AdminDashboard{}, nil
		},
	}, "transitional-key", users, sessions, AuthConfig{SessionLifetime: time.Hour})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	request.Header.Set("Authorization", "Bearer transitional-key")
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || called {
		t.Fatalf("status = %d and handler_called = %t; want forbidden without invoking handler", response.Code, called)
	}
}

func TestAdminRBACEndpointsRequirePermissionsAndCSRF(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		permission string
	}{
		{name: "users", method: http.MethodGet, path: "/api/v1/admin/users", permission: "manage users"},
		{name: "user role options", method: http.MethodGet, path: "/api/v1/admin/users/role-options", permission: "manage users"},
		{name: "roles", method: http.MethodGet, path: "/api/v1/admin/roles", permission: "manage roles"},
		{name: "role permission options", method: http.MethodGet, path: "/api/v1/admin/roles/permission-options", permission: "manage roles"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			user := repository.AuthenticatedUser{ID: 42, Name: "Budi", Permissions: []string{"view tickets"}}
			users := authStoreStub{
				authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
					return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
				},
				getUser: func(context.Context, int64) (repository.AuthenticatedUser, error) {
					return user, nil
				},
			}
			sessions := newTestSessionStore(t)
			token, _, err := sessions.Create(user.ID)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			router := NewRouterWithAuth(nil, "transitional-key", users, sessions, AuthConfig{SessionLifetime: time.Hour})
			request := httptest.NewRequest(test.method, test.path, nil)
			request.Header.Set("Authorization", "Bearer transitional-key")
			request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want forbidden: %s", response.Code, response.Body.String())
			}
		})
	}

	for _, test := range []struct {
		name       string
		path       string
		permission string
	}{
		{name: "user create", path: "/api/v1/admin/users", permission: "manage users"},
		{name: "role create", path: "/api/v1/admin/roles", permission: "manage roles"},
	} {
		t.Run(test.name+" requires CSRF", func(t *testing.T) {
			user := repository.AuthenticatedUser{ID: 42, Name: "Budi", Permissions: []string{test.permission}}
			users := authStoreStub{
				authenticate: func(context.Context, string, string) (repository.AuthenticatedUser, error) {
					return repository.AuthenticatedUser{}, repository.ErrInvalidCredentials
				},
				getUser: func(context.Context, int64) (repository.AuthenticatedUser, error) {
					return user, nil
				},
			}
			sessions := newTestSessionStore(t)
			token, _, err := sessions.Create(user.ID)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			router := NewRouterWithAuth(nil, "transitional-key", users, sessions, AuthConfig{SessionLifetime: time.Hour})
			request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(`{}`))
			request.Header.Set("Authorization", "Bearer transitional-key")
			request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), "csrf_token_mismatch") {
				t.Fatalf("status = %d, body = %q; want CSRF denial", response.Code, response.Body.String())
			}
		})
	}
}

func newTestSessionStore(t *testing.T) *sessionauth.FileStore {
	t.Helper()
	store, err := sessionauth.NewFileStore(t.TempDir(), time.Hour)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}
	return store
}
