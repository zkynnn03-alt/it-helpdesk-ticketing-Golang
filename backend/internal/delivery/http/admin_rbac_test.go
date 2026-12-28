package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type adminRBACStoreStub struct {
	adminRBACStore
	createUser func(context.Context, repository.AdminRBACUserInput, repository.AdminRBACActor) (repository.AdminRBACUser, error)
}

func (s adminRBACStoreStub) CreateAdminRBACUser(
	ctx context.Context,
	input repository.AdminRBACUserInput,
	actor repository.AdminRBACActor,
) (repository.AdminRBACUser, error) {
	return s.createUser(ctx, input, actor)
}

type ticketStoreWithAdminRBAC struct {
	ticketStoreStub
	adminRBACStoreStub
}

func TestCreateAdminRBACUserUsesGoSessionActor(t *testing.T) {
	user := repository.AuthenticatedUser{
		ID:          42,
		Name:        "Authenticated Admin",
		Permissions: []string{"manage users"},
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
	token, session, err := sessions.Create(user.ID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var receivedActor repository.AdminRBACActor
	store := ticketStoreWithAdminRBAC{
		ticketStoreStub: ticketStoreStub{},
		adminRBACStoreStub: adminRBACStoreStub{
			createUser: func(_ context.Context, input repository.AdminRBACUserInput, actor repository.AdminRBACActor) (repository.AdminRBACUser, error) {
				receivedActor = actor
				if input.Email != "new@example.test" {
					t.Errorf("input email = %q, want new@example.test", input.Email)
				}
				return repository.AdminRBACUser{
					ID: 19, Name: "New User", Email: input.Email, Roles: []repository.AdminRBACRole{},
				}, nil
			},
		},
	}
	router := NewRouterWithAuth(store, "internal-key", users, sessions, AuthConfig{SessionLifetime: time.Hour})
	body := `{"name":"New User","email":"new@example.test","password":"password123","password_confirmation":"password123","role":"IT Staff","actor_id":999,"actor_name":"spoofed"}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer internal-key")
	request.Header.Set("X-CSRF-Token", session.CSRFToken)
	request.Header.Set("X-Helpdesk-Client-IP", "192.0.2.10")
	request.Header.Set("X-Helpdesk-Client-User-Agent", "Browser Fixture")
	request.RemoteAddr = "127.0.0.1:8080"
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if receivedActor.UserID != user.ID || receivedActor.Name != user.Name {
		t.Fatalf("actor = %#v; want session user %d %q", receivedActor, user.ID, user.Name)
	}
	if receivedActor.IPAddress != "192.0.2.10" || receivedActor.UserAgent != "Browser Fixture" {
		t.Fatalf("request metadata = %#v; want forwarded client metadata", receivedActor)
	}
	var created repository.AdminRBACUser
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ID != 19 || created.Email != "new@example.test" {
		t.Fatalf("created user = %#v", created)
	}
}

func TestAdminRBACPermissionMappings(t *testing.T) {
	tests := []struct {
		method     string
		path       string
		permission string
	}{
		{method: http.MethodGet, path: "/api/v1/admin/users", permission: "manage users"},
		{method: http.MethodPost, path: "/api/v1/admin/users", permission: "manage users"},
		{method: http.MethodGet, path: "/api/v1/admin/users/role-options", permission: "manage users"},
		{method: http.MethodDelete, path: "/api/v1/admin/users/12", permission: "manage users"},
		{method: http.MethodGet, path: "/api/v1/admin/roles", permission: "manage roles"},
		{method: http.MethodPut, path: "/api/v1/admin/roles/4", permission: "manage roles"},
		{method: http.MethodGet, path: "/api/v1/admin/roles/permission-options", permission: "manage roles"},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, nil)
		permission, _, ok := adminPermissionForRequest(request)
		if !ok || permission != test.permission {
			t.Errorf("%s %s => %q, %t; want %q, true", test.method, test.path, permission, ok, test.permission)
		}
	}
}

func TestDuplicateAdminRBACRoleUsesExistingValidationMessage(t *testing.T) {
	response := httptest.NewRecorder()

	writeAdminRBACRoleMutationError(response, repository.ErrAdminRBACConflict)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	var body struct {
		Errors map[string]string `json:"errors"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Errors["name"] != "Role sudah terdaftar." {
		t.Fatalf("name error = %q, want existing form message", body.Errors["name"])
	}
}
