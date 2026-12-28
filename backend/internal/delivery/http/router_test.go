package http

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"it-helpdesk-ticketing-golang/backend/internal/broadcast"
	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type ticketStoreStub struct {
	categories               func(context.Context) ([]repository.Category, error)
	readTicket               func(context.Context, string) (repository.PublicTicket, error)
	readReceipt              func(context.Context, string) (repository.TicketSuccessReceipt, error)
	search                   func(context.Context, string, int, int) (repository.PublicTicketSearch, error)
	create                   func(context.Context, repository.CreateGuestTicketInput) (repository.TicketReceipt, error)
	dashboard                func(context.Context) (repository.AdminDashboard, error)
	report                   func(context.Context, string, string) (repository.AdminReport, error)
	exportReport             func(context.Context, string, string, string) ([]byte, error)
	masterList               func(context.Context, string) (any, error)
	masterCreate             func(context.Context, string, repository.AdminMasterDataInput) (int64, error)
	masterUpdate             func(context.Context, string, int64, repository.AdminMasterDataInput) error
	masterDelete             func(context.Context, string, int64, repository.AdminMasterDataInput) (repository.AdminMasterDataDeleteResult, error)
	appearanceColors         func(context.Context) (repository.AppearanceColors, error)
	adminList                func(context.Context, map[string]string, int, int) (repository.AdminTicketPage, error)
	activityLogs             func(context.Context, map[string]string, int, int) (repository.AdminActivityLogPage, error)
	permissions              func(context.Context, int, int) (repository.AdminPermissionPage, error)
	notifications            func(context.Context, int64, int, int) (repository.AdminNotificationPage, error)
	unreadNotificationCount  func(context.Context, int64) (int64, error)
	markNotificationRead     func(context.Context, int64, string) error
	markAllNotificationsRead func(context.Context, int64) error
	adminOptions             func(context.Context) (repository.AdminTicketCreateOptions, error)
	adminGet                 func(context.Context, int64, repository.AuthenticatedUser) (repository.AdminTicketDetail, error)
	adminProofFile           func(context.Context, int64, int64) (repository.AdminTicketProofFile, error)
	adminCreate              func(context.Context, repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error)
	adminUpdate              func(context.Context, int64, repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	takeOver                 func(context.Context, int64, repository.TakeOverAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	reopen                   func(context.Context, int64, repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	resolve                  func(context.Context, int64, repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	delete                   func(context.Context, int64, repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error)
}

type ticketEventPublisherStub struct {
	events []broadcast.Event
}

func (s *ticketEventPublisherStub) Publish(_ context.Context, event broadcast.Event) error {
	s.events = append(s.events, event)
	return nil
}

func TestAdminTicketCreateAndResolvePublishExistingEventPayloads(t *testing.T) {
	publisher := &ticketEventPublisherStub{}
	router := newRouter(ticketStoreStub{
		adminCreate: func(context.Context, repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error) {
			return repository.AdminTicketCreateResult{
				ID: 19, TicketNumber: "TKT-20261124-0001", Title: "Laptop bermasalah",
				ReporterName: "Pelapor", NotifiableUserIDs: []int64{7, 8}, UnreadCount: 3,
			}, nil
		},
		resolve: func(_ context.Context, ticketID int64, _ repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			if ticketID != 19 {
				t.Fatalf("ResolveAdminTicket() ticket ID = %d, want 19", ticketID)
			}
			return repository.AdminTicketUpdateResult{
				ID: 19, TicketNumber: "TKT-20261124-0001", Title: "Laptop bermasalah",
				NotifiableUserIDs: []int64{7, 8},
			}, nil
		},
	}, "test-key", nil, nil, publisher)

	createRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets", strings.NewReader(`{
		"actor_id":2,"actor_name":"Admin","actor_type":"Superadmin",
		"reporter_name":"Pelapor","reporter_department":"Finance",
		"title":"Laptop bermasalah","description":"Laptop tidak dapat dinyalakan.","category_id":3
	}`))
	createRequest.Header.Set("Authorization", "Bearer test-key")
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d: %s", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}
	if len(publisher.events) != 1 || publisher.events[0].Name != "NewTicketNotification" ||
		publisher.events[0].Payload["unread_count"] != int64(3) ||
		publisher.events[0].Payload["reporter_name"] != "Pelapor" {
		t.Fatalf("create event = %#v", publisher.events)
	}

	resolveRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/19/resolve", strings.NewReader(`{
		"actor_id":2,"actor_name":"Admin","actor_type":"Superadmin",
		"resolution_notes":"Sudah diperbaiki","lock_minutes":30
	}`))
	resolveRequest.Header.Set("Authorization", "Bearer test-key")
	resolveResponse := httptest.NewRecorder()
	router.ServeHTTP(resolveResponse, resolveRequest)
	if resolveResponse.Code != http.StatusOK {
		t.Fatalf("resolve status = %d, want %d: %s", resolveResponse.Code, http.StatusOK, resolveResponse.Body.String())
	}
	if len(publisher.events) != 2 || publisher.events[1].Name != `App\Events\TicketResolvedBroadcastEvent` ||
		publisher.events[1].Payload["resolved_by"] != "Admin" ||
		publisher.events[1].Payload["type"] != "ticket_resolved" {
		t.Fatalf("resolve event = %#v", publisher.events)
	}
}

func (s ticketStoreStub) GetActiveCategories(ctx context.Context) ([]repository.Category, error) {
	return s.categories(ctx)
}

func (s ticketStoreStub) GetPublicTicket(ctx context.Context, ticketNumber string) (repository.PublicTicket, error) {
	return s.readTicket(ctx, ticketNumber)
}

func (s ticketStoreStub) GetTicketSuccessReceipt(ctx context.Context, ticketNumber string) (repository.TicketSuccessReceipt, error) {
	return s.readReceipt(ctx, ticketNumber)
}

func (s ticketStoreStub) SearchPublicTickets(ctx context.Context, reporterName string, page, perPage int) (repository.PublicTicketSearch, error) {
	return s.search(ctx, reporterName, page, perPage)
}

func (s ticketStoreStub) CreateGuestTicket(ctx context.Context, input repository.CreateGuestTicketInput) (repository.TicketReceipt, error) {
	return s.create(ctx, input)
}

func (s ticketStoreStub) GetAdminDashboard(ctx context.Context) (repository.AdminDashboard, error) {
	return s.dashboard(ctx)
}

func (s ticketStoreStub) GetAdminReport(ctx context.Context, dateFrom, dateTo string) (repository.AdminReport, error) {
	return s.report(ctx, dateFrom, dateTo)
}

func (s ticketStoreStub) ExportAdminReport(ctx context.Context, dateFrom, dateTo, printedAt string) ([]byte, error) {
	return s.exportReport(ctx, dateFrom, dateTo, printedAt)
}

func (s ticketStoreStub) ListAdminMasterData(ctx context.Context, resource string) (any, error) {
	return s.masterList(ctx, resource)
}

func (s ticketStoreStub) CreateAdminMasterData(ctx context.Context, resource string, input repository.AdminMasterDataInput) (int64, error) {
	return s.masterCreate(ctx, resource, input)
}

func (s ticketStoreStub) UpdateAdminMasterData(ctx context.Context, resource string, id int64, input repository.AdminMasterDataInput) error {
	return s.masterUpdate(ctx, resource, id, input)
}

func (s ticketStoreStub) DeleteAdminMasterData(ctx context.Context, resource string, id int64, input repository.AdminMasterDataInput) (repository.AdminMasterDataDeleteResult, error) {
	return s.masterDelete(ctx, resource, id, input)
}

func (s ticketStoreStub) GetAppearanceColors(ctx context.Context) (repository.AppearanceColors, error) {
	return s.appearanceColors(ctx)
}

func (s ticketStoreStub) ListAdminTickets(ctx context.Context, filters map[string]string, page, perPage int) (repository.AdminTicketPage, error) {
	return s.adminList(ctx, filters, page, perPage)
}

func (s ticketStoreStub) ListAdminActivityLogs(ctx context.Context, filters map[string]string, page, perPage int) (repository.AdminActivityLogPage, error) {
	return s.activityLogs(ctx, filters, page, perPage)
}

func (s ticketStoreStub) ListAdminPermissions(ctx context.Context, page, perPage int) (repository.AdminPermissionPage, error) {
	return s.permissions(ctx, page, perPage)
}

func (s ticketStoreStub) ListAdminNotifications(ctx context.Context, userID int64, page, perPage int) (repository.AdminNotificationPage, error) {
	return s.notifications(ctx, userID, page, perPage)
}

func (s ticketStoreStub) UnreadAdminNotificationCount(ctx context.Context, userID int64) (int64, error) {
	return s.unreadNotificationCount(ctx, userID)
}

func (s ticketStoreStub) MarkAdminNotificationAsRead(ctx context.Context, userID int64, notificationID string) error {
	return s.markNotificationRead(ctx, userID, notificationID)
}

func (s ticketStoreStub) MarkAllAdminNotificationsAsRead(ctx context.Context, userID int64) error {
	return s.markAllNotificationsRead(ctx, userID)
}

func (s ticketStoreStub) GetAdminTicketCreateOptions(ctx context.Context) (repository.AdminTicketCreateOptions, error) {
	return s.adminOptions(ctx)
}

func (s ticketStoreStub) GetAdminTicket(ctx context.Context, ticketID int64, user repository.AuthenticatedUser) (repository.AdminTicketDetail, error) {
	return s.adminGet(ctx, ticketID, user)
}

func (s ticketStoreStub) GetAdminTicketProofFile(ctx context.Context, ticketID, attachmentID int64) (repository.AdminTicketProofFile, error) {
	return s.adminProofFile(ctx, ticketID, attachmentID)
}

func (s ticketStoreStub) CreateAdminTicket(ctx context.Context, input repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error) {
	return s.adminCreate(ctx, input)
}

func (s ticketStoreStub) UpdateAdminTicket(ctx context.Context, ticketID int64, input repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
	return s.adminUpdate(ctx, ticketID, input)
}

func (s ticketStoreStub) TakeOverAdminTicket(ctx context.Context, ticketID int64, input repository.TakeOverAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
	return s.takeOver(ctx, ticketID, input)
}

func (s ticketStoreStub) ReopenAdminTicket(ctx context.Context, ticketID int64, input repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
	return s.reopen(ctx, ticketID, input)
}

func (s ticketStoreStub) ResolveAdminTicket(ctx context.Context, ticketID int64, input repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
	return s.resolve(ctx, ticketID, input)
}

func (s ticketStoreStub) DeleteAdminTicket(ctx context.Context, ticketID int64, input repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error) {
	return s.delete(ctx, ticketID, input)
}

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	response := httptest.NewRecorder()

	NewRouter(nil).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want application/json; charset=utf-8", contentType)
	}
	if body := strings.TrimSpace(response.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("body = %q, want %q", body, `{"status":"ok"}`)
	}
}

func TestHealthEndpointRejectsOtherMethods(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/health", nil)
	response := httptest.NewRecorder()

	NewRouter(nil).ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestGetPublicTicket(t *testing.T) {
	createdAt := time.Date(2026, 11, 12, 9, 30, 0, 0, time.UTC)
	router := NewRouter(ticketStoreStub{
		readTicket: func(_ context.Context, ticketNumber string) (repository.PublicTicket, error) {
			if ticketNumber != "TKT-20261112-0001" {
				t.Errorf("ticket number = %q, want TKT-20261112-0001", ticketNumber)
			}
			return repository.PublicTicket{
				TicketNumber: "TKT-20261112-0001",
				Title:        "Network issue",
				Category:     "Network",
				Status: repository.PublicStatus{
					Name:       "In Progress",
					ColorToken: "warning",
				},
				CreatedAt: createdAt,
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/tkt-20261112-0001", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	for _, field := range []string{
		`"ticket_number":"TKT-20261112-0001"`,
		`"category":"Network"`,
		`"name":"In Progress"`,
		`"created_at":"2026-11-12T09:30:00Z"`,
	} {
		if !strings.Contains(body, field) {
			t.Errorf("response body %q does not contain %q", body, field)
		}
	}
	for _, privateField := range []string{"reporter_name", "description", "resolution_notes"} {
		if strings.Contains(body, privateField) {
			t.Errorf("response body must not expose %q", privateField)
		}
	}
}

func TestGetPublicTicketNotFound(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		readTicket: func(context.Context, string) (repository.PublicTicket, error) {
			return repository.PublicTicket{}, sql.ErrNoRows
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261112-0404", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if !strings.Contains(response.Body.String(), `"error":"ticket_not_found"`) {
		t.Fatalf("body = %q, want ticket_not_found error", response.Body.String())
	}
}

func TestGetTicketSuccessReceipt(t *testing.T) {
	createdAt := time.Date(2026, 11, 23, 9, 30, 0, 0, time.FixedZone("Jakarta", 7*60*60))
	router := NewRouter(ticketStoreStub{
		readReceipt: func(_ context.Context, ticketNumber string) (repository.TicketSuccessReceipt, error) {
			if ticketNumber != "TKT-20261123-0001" {
				t.Fatalf("ticket number = %q, want TKT-20261123-0001", ticketNumber)
			}
			return repository.TicketSuccessReceipt{
				TicketNumber: ticketNumber,
				Title:        "Komputer bermasalah",
				ReporterName: "Budi",
				CreatedAt:    createdAt,
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261123-0001/receipt", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ticket receipt status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{
		`"ticket_number":"TKT-20261123-0001"`,
		`"reporter_name":"Budi"`,
		`"created_at":"2026-11-23T09:30:00+07:00"`,
	} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("receipt body %q does not contain %q", response.Body.String(), field)
		}
	}
}

func TestGetPublicTicketInvalidNumber(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		readTicket: func(context.Context, string) (repository.PublicTicket, error) {
			t.Fatal("repository called for invalid ticket number")
			return repository.PublicTicket{}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261112-0001"+strings.Repeat("x", 26), nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestGetPublicTicketRepositoryErrorIsNotExposed(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		readTicket: func(context.Context, string) (repository.PublicTicket, error) {
			return repository.PublicTicket{}, errors.New("database details")
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261112-0001", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "database details") {
		t.Fatalf("database error leaked in response body: %q", response.Body.String())
	}
}

func TestGetPublicTicketRejectsMalformedNumber(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		readTicket: func(_ context.Context, ticketNumber string) (repository.PublicTicket, error) {
			t.Fatal("repository called for malformed ticket number")
			return repository.PublicTicket{}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+url.PathEscape("TKT 20261112 0001"), nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestGetActiveCategories(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		categories: func(context.Context) ([]repository.Category, error) {
			return []repository.Category{{ID: 1, Name: "NETWORK"}}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"name":"NETWORK"`) {
		t.Fatalf("body = %q, want active category", response.Body.String())
	}
}

func TestCreateGuestTicket(t *testing.T) {
	publisher := &ticketEventPublisherStub{}
	router := newRouter(ticketStoreStub{
		create: func(_ context.Context, input repository.CreateGuestTicketInput) (repository.TicketReceipt, error) {
			if input.ReporterName != "Budi Santoso" || input.CategoryID != 7 {
				t.Errorf("input = %+v, want validated guest ticket input", input)
			}
			return repository.TicketReceipt{
				ID:                42,
				TicketNumber:      "TKT-20261112-0001",
				Title:             "Komputer tidak dapat menyala",
				ReporterName:      input.ReporterName,
				NotifiableUserIDs: []int64{7, 9},
				UnreadCount:       3,
			}, nil
		},
	}, "", nil, nil, publisher)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
		"reporter_name":" Budi Santoso ",
		"reporter_department":"TRL",
		"reporter_floor":"5",
		"location":"Ruang IT",
		"category_id":7,
		"description":"Komputer tidak dapat menyala sejak pagi hari."
	}`))
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261112-0001"`) {
		t.Fatalf("body = %q, want created ticket receipt", response.Body.String())
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(publisher.events))
	}
	event := publisher.events[0]
	if event.Name != "NewTicketNotification" || len(event.UserIDs) != 2 ||
		event.UserIDs[0] != 7 || event.UserIDs[1] != 9 ||
		event.Payload["ticket_id"] != int64(42) ||
		event.Payload["ticket_number"] != "TKT-20261112-0001" ||
		event.Payload["title"] != "Komputer tidak dapat menyala" ||
		event.Payload["reporter_name"] != "Budi Santoso" ||
		event.Payload["unread_count"] != int64(3) ||
		event.Payload["action"] != "new_ticket" {
		t.Fatalf("published event = %+v, want Laravel-compatible guest ticket notification", event)
	}
}

func TestCreateGuestTicketValidatesInputBeforeCallingRepository(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		create: func(context.Context, repository.CreateGuestTicketInput) (repository.TicketReceipt, error) {
			t.Fatal("repository called for invalid ticket")
			return repository.TicketReceipt{}, nil
		},
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
		"reporter_name":"",
		"reporter_department":"Other",
		"category_id":0,
		"description":"short"
	}`))
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	body := response.Body.String()
	for _, field := range []string{"reporter_name", "reporter_department", "description", "category_id"} {
		if !strings.Contains(body, `"`+field+`"`) {
			t.Errorf("response body %q does not report %q validation error", body, field)
		}
	}
}

func TestAdminTicketCreateAndDetailErrorResponses(t *testing.T) {
	router := NewRouterWithAPIKey(ticketStoreStub{
		adminGet: func(_ context.Context, ticketID int64, user repository.AuthenticatedUser) (repository.AdminTicketDetail, error) {
			if ticketID != 17 || user.ID != 0 {
				t.Fatalf("GetAdminTicket(%d, %#v) received unexpected arguments", ticketID, user)
			}
			return repository.AdminTicketDetail{}, repository.ErrAdminTicketNotFound
		},
		adminCreate: func(context.Context, repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error) {
			t.Fatal("CreateAdminTicket() must not be called for invalid input")
			return repository.AdminTicketCreateResult{}, nil
		},
	}, "test-key")

	detailRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets/17", nil)
	detailRequest.Header.Set("Authorization", "Bearer test-key")
	detailResponse := httptest.NewRecorder()
	router.ServeHTTP(detailResponse, detailRequest)
	if detailResponse.Code != http.StatusNotFound {
		t.Fatalf("admin ticket detail status = %d, want %d", detailResponse.Code, http.StatusNotFound)
	}

	createRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets", strings.NewReader(`{}`))
	createRequest.Header.Set("Authorization", "Bearer test-key")
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid admin ticket create status = %d, want %d", createResponse.Code, http.StatusUnprocessableEntity)
	}
}

func TestAdminTicketCreateOptionsRequireAdminAccess(t *testing.T) {
	router := NewRouterWithAPIKey(ticketStoreStub{
		adminOptions: func(context.Context) (repository.AdminTicketCreateOptions, error) {
			return repository.AdminTicketCreateOptions{
				Categories:  []repository.Category{},
				Departments: []repository.AdminTicketDepartment{},
				Priorities:  []repository.AdminTicketPriority{},
				Statuses:    []repository.AdminTicketStatus{},
				PICUsers:    []repository.AdminTicketPIC{},
			}, nil
		},
	}, "test-key")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets/options", nil)
	request.Header.Set("Authorization", "Bearer test-key")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("admin ticket options status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{`"categories":[]`, `"departments":[]`, `"priorities":[]`, `"statuses":[]`, `"picUsers":[]`} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("admin ticket options body %q does not contain %q", response.Body.String(), field)
		}
	}
}

func TestSearchPublicTickets(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		search: func(_ context.Context, reporterName string, page, perPage int) (repository.PublicTicketSearch, error) {
			if reporterName != "Siti Nurhaliza" || page != 2 || perPage != 10 {
				t.Errorf("search parameters = %q, %d, %d", reporterName, page, perPage)
			}

			from, to := 11, 12
			return repository.PublicTicketSearch{
				Data: []repository.PublicTicketSearchItem{{
					ID:           12,
					TicketNumber: "TKT-20261112-0002",
					Title:        "Wi-Fi issue",
					Status:       repository.PublicStatusSummary{Name: "Open", ColorToken: "blue"},
				}},
				Total:    12,
				From:     &from,
				To:       &to,
				Page:     2,
				LastPage: 2,
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tickets?reporter_name=Siti+Nurhaliza&page=2", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	for _, field := range []string{
		`"ticket_number":"TKT-20261112-0002"`,
		`"total":12`,
		`"from":11`,
		`"to":12`,
		`"url":"/cek-status?search_term=Siti+Nurhaliza\u0026search_type=reporter_name"`,
	} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("response body %q does not contain %q", response.Body.String(), field)
		}
	}

}

func TestAdminTicketListRequiresInternalAPIKey(t *testing.T) {
	store := ticketStoreStub{
		adminList: func(context.Context, map[string]string, int, int) (repository.AdminTicketPage, error) {
			return repository.AdminTicketPage{Data: []repository.AdminTicket{}, Page: 1, LastPage: 1}, nil
		},
	}

	t.Run("rejects missing key", func(t *testing.T) {
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(
			response,
			httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets", nil),
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
	})

	t.Run("accepts valid key", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets", nil)
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()

		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
	})
}

func TestAdminActivityLogListRequiresInternalAPIKeyAndPreservesFilters(t *testing.T) {
	store := ticketStoreStub{
		activityLogs: func(_ context.Context, filters map[string]string, page, perPage int) (repository.AdminActivityLogPage, error) {
			if filters["keyword"] != "login" || filters["date_from"] != "2026-11-01" {
				t.Errorf("filters = %#v, want keyword and date_from", filters)
			}
			if page != 2 || perPage != 20 {
				t.Errorf("pagination = (%d, %d), want (2, 20)", page, perPage)
			}
			return repository.AdminActivityLogPage{
				Data:     []repository.AdminActivityLog{{ID: 8, Action: "user_login"}},
				Users:    []repository.AdminActivityLogUser{{ID: 3, Name: "Budi"}},
				Actions:  []string{"user_login"},
				Total:    21,
				Page:     2,
				LastPage: 2,
			}, nil
		},
	}

	t.Run("rejects missing key", func(t *testing.T) {
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(
			response,
			httptest.NewRequest(http.MethodGet, "/api/v1/admin/activity-logs", nil),
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns logs and filtered pagination links", func(t *testing.T) {
		request := httptest.NewRequest(
			http.MethodGet,
			"/api/v1/admin/activity-logs?keyword=login&date_from=2026-11-01&page=2",
			nil,
		)
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
		for _, field := range []string{
			`"description":null`,
			`"actions":["user_login"]`,
			`"/admin/logs/activity?date_from=2026-11-01\u0026keyword=login"`,
		} {
			if !strings.Contains(response.Body.String(), field) {
				t.Errorf("body %q does not contain %q", response.Body.String(), field)
			}
		}
	})
}

func TestAdminPermissionListRequiresInternalAPIKeyAndPreservesPagination(t *testing.T) {
	from, to := 16, 17
	store := ticketStoreStub{
		permissions: func(_ context.Context, page, perPage int) (repository.AdminPermissionPage, error) {
			if page != 2 || perPage != 15 {
				t.Fatalf("pagination = (%d, %d), want (2, 15)", page, perPage)
			}
			return repository.AdminPermissionPage{
				Data:     []repository.AdminPermission{{ID: 16, Name: "view activity log"}},
				Total:    17,
				From:     &from,
				To:       &to,
				Page:     2,
				LastPage: 2,
			}, nil
		},
	}
	router := NewRouterWithAPIKey(store, "internal-test-key")

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/permissions?page=2", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/permissions?page=2", nil)
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s; want %d", response.Code, response.Body.String(), http.StatusOK)
	}

	var result struct {
		Data  []repository.AdminPermission `json:"data"`
		Links []map[string]any             `json:"links"`
		Total int64                        `json:"total"`
		From  *int                         `json:"from"`
		To    *int                         `json:"to"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result.Data) != 1 || result.Data[0].Name != "view activity log" ||
		result.Total != 17 || result.From == nil || *result.From != 16 ||
		result.To == nil || *result.To != 17 || len(result.Links) != 4 {
		t.Fatalf("result = %#v", result)
	}
}

func TestAdminPermissionListAcceptsAuthorizedGoSession(t *testing.T) {
	for _, test := range []struct {
		name        string
		permissions []string
		wantStatus  int
	}{
		{name: "permission granted", permissions: []string{"view activity log"}, wantStatus: http.StatusOK},
		{name: "permission denied", permissions: []string{"manage users"}, wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := ticketStoreStub{
				permissions: func(_ context.Context, page, perPage int) (repository.AdminPermissionPage, error) {
					return repository.AdminPermissionPage{
						Data:     []repository.AdminPermission{{ID: 1, Name: "view activity log"}},
						Page:     page,
						LastPage: 1,
					}, nil
				},
			}
			user := repository.AuthenticatedUser{
				ID:          7,
				Name:        "Budi",
				Email:       "budi@example.test",
				Permissions: test.permissions,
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
			token, _, err := sessions.CreateWithLifetime(user.ID, time.Hour)
			if err != nil {
				t.Fatalf("create session: %v", err)
			}
			router := NewRouterWithAuth(store, "", users, sessions, AuthConfig{
				SessionLifetime: time.Hour,
			})

			request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/permissions", nil)
			request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.wantStatus, response.Body.String())
			}
		})
	}
}

func TestAdminNotificationsRequireInternalKeyAndUseSuppliedUserID(t *testing.T) {
	const notificationID = "123e4567-e89b-12d3-a456-426614174000"
	store := ticketStoreStub{
		notifications: func(_ context.Context, userID int64, page, perPage int) (repository.AdminNotificationPage, error) {
			if userID != 7 || page != 2 || perPage != 20 {
				t.Errorf("arguments = (%d, %d, %d), want (7, 2, 20)", userID, page, perPage)
			}
			return repository.AdminNotificationPage{
				Data:        []repository.AdminNotification{{ID: notificationID, Data: map[string]any{"ticket_id": float64(42)}}},
				CurrentPage: 2,
				LastPage:    2,
				Total:       21,
				UnreadCount: 3,
			}, nil
		},
		unreadNotificationCount: func(_ context.Context, userID int64) (int64, error) {
			if userID != 7 {
				t.Errorf("unread count user ID = %d, want 7", userID)
			}
			return 3, nil
		},
		markNotificationRead: func(_ context.Context, userID int64, id string) error {
			if userID != 7 || id != notificationID {
				t.Errorf("mark notification args = (%d, %q)", userID, id)
			}
			return nil
		},
		markAllNotificationsRead: func(_ context.Context, userID int64) error {
			if userID != 7 {
				t.Errorf("mark all user ID = %d, want 7", userID)
			}
			return nil
		},
	}
	router := NewRouterWithAPIKey(store, "internal-test-key")

	t.Run("list rejects missing key and returns user-specific notifications", func(t *testing.T) {
		unauthorized := httptest.NewRecorder()
		router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/admin/notifications?user_id=7&page=2", nil))
		if unauthorized.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
		}

		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/notifications?user_id=7&page=2", nil)
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
		if !strings.Contains(response.Body.String(), `"unread_count":3`) ||
			!strings.Contains(response.Body.String(), `"current_page":2`) {
			t.Fatalf("unexpected notification response: %s", response.Body.String())
		}
	})

	t.Run("read mutations are scoped to supplied user", func(t *testing.T) {
		for _, path := range []string{
			"/api/v1/admin/notifications/" + notificationID + "/read",
			"/api/v1/admin/notifications/read-all",
		} {
			request := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"user_id":7}`))
			request.Header.Set("Authorization", "Bearer internal-test-key")
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusNoContent {
				t.Errorf("%s status = %d, want %d: %s", path, response.Code, http.StatusNoContent, response.Body.String())
			}
		}
	})
}

func TestAdminDashboardRequiresInternalAPIKeyAndReturnsContract(t *testing.T) {
	store := ticketStoreStub{
		dashboard: func(context.Context) (repository.AdminDashboard, error) {
			return repository.AdminDashboard{
				Metrics: repository.AdminDashboardMetrics{
					Total: 4, Open: 1, InProgress: 1, Waiting: 1, Resolved: 1, Unresolved: 3, Urgent: 2,
				},
				CategoryBreakdown: []repository.AdminDashboardCategoryCount{{Name: "NETWORK", Count: 2}},
				UrgentTickets:     []repository.AdminDashboardTicket{},
				ITeam:             []repository.AdminDashboardTeamMember{},
				WorkflowStatuses: map[string]repository.AdminDashboardStatus{
					"open": {Name: "Open", ColorHex: "#2563EB"},
				},
			}, nil
		},
	}

	t.Run("rejects missing key", func(t *testing.T) {
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(
			response,
			httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil),
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns dashboard data with valid key", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()

		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
		for _, field := range []string{
			`"metrics":{"total":4,"open":1,"in_progress":1,"waiting":1,"resolved":1,"unresolved":3,"urgent":2}`,
			`"categoryBreakdown":[{"name":"NETWORK","count":2}]`,
			`"urgentTickets":[]`,
			`"itTeam":[]`,
			`"workflowStatuses":{"open":{"name":"Open","color_hex":"#2563EB"}}`,
		} {
			if !strings.Contains(response.Body.String(), field) {
				t.Errorf("response body %q does not contain %q", response.Body.String(), field)
			}
		}
	})
}

func TestAdminReportRequiresInternalAPIKeyAndPreservesDateFilter(t *testing.T) {
	store := ticketStoreStub{
		report: func(_ context.Context, dateFrom, dateTo string) (repository.AdminReport, error) {
			if dateFrom != "2026-11-01" || dateTo != "2026-11-18" {
				t.Errorf("report dates = %q to %q", dateFrom, dateTo)
			}
			return repository.AdminReport{
				DateFrom:     dateFrom,
				DateTo:       dateTo,
				TotalTickets: 2,
				ByCategory:   []repository.AdminReportBreakdown{{Name: "NETWORK", Count: 2}},
				ByStatus:     []repository.AdminReportBreakdown{},
				ByPriority:   []repository.AdminReportBreakdown{},
				Tickets:      []repository.AdminReportTicket{},
			}, nil
		},
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/reports?date_from=2026-11-01&date_to=2026-11-18", nil)
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, field := range []string{
		`"dateFrom":"2026-11-01"`,
		`"dateTo":"2026-11-18"`,
		`"totalTickets":2`,
		`"byCategory":[{"name":"NETWORK","count":2}]`,
		`"tickets":[]`,
	} {
		if !strings.Contains(response.Body.String(), field) {
			t.Errorf("response body %q does not contain %q", response.Body.String(), field)
		}
	}
}

func TestAdminReportCSVIncludesUTF8BOMAndPassesPrintedTime(t *testing.T) {
	store := ticketStoreStub{
		exportReport: func(_ context.Context, dateFrom, dateTo, printedAt string) ([]byte, error) {
			if dateFrom != "2026-11-01" || dateTo != "2026-11-18" || printedAt != "18 November 2026 16:00" {
				t.Errorf("export arguments = %q, %q, %q", dateFrom, dateTo, printedAt)
			}
			return []byte{0xEF, 0xBB, 0xBF, 't', 'i', 'c', 'k', 'e', 't'}, nil
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/reports/export?date_from=2026-11-01&date_to=2026-11-18&printed_at=18+November+2026+16%3A00", nil)
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "text/csv; charset=UTF-8" {
		t.Errorf("Content-Type = %q, want text/csv; charset=UTF-8", contentType)
	}
	if !strings.HasPrefix(response.Body.String(), "\xEF\xBB\xBFticket") {
		t.Errorf("CSV body = %q, expected UTF-8 BOM and CSV content", response.Body.String())
	}
}

func TestAdminMasterDataEndpointsRequireInternalKeyAndPreserveDeletionGuard(t *testing.T) {
	store := ticketStoreStub{
		masterList: func(_ context.Context, resource string) (any, error) {
			if resource != "categories" {
				t.Errorf("resource = %q, want categories", resource)
			}
			return []repository.AdminMasterCategory{{ID: 2, Name: "NETWORK", IsActive: true, TicketsCount: 1}}, nil
		},
		masterDelete: func(_ context.Context, resource string, id int64, input repository.AdminMasterDataInput) (repository.AdminMasterDataDeleteResult, error) {
			if resource != "categories" || id != 2 {
				t.Errorf("delete arguments = %q, %d", resource, id)
			}
			if input.ActorID != 7 || input.ActorName != "Budi" {
				t.Errorf("delete actor = %d, %q", input.ActorID, input.ActorName)
			}
			return repository.AdminMasterDataDeleteResult{Name: "NETWORK", TicketCount: 1}, nil
		},
	}

	t.Run("list rejects missing key", func(t *testing.T) {
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(
			response,
			httptest.NewRequest(http.MethodGet, "/api/v1/admin/master/categories", nil),
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
	})

	t.Run("list returns ticket count", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/master/categories", nil)
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
		if !strings.Contains(response.Body.String(), `"tickets_count":1`) {
			t.Fatalf("body = %q, want category ticket count", response.Body.String())
		}
	})

	t.Run("delete conflict keeps referenced master data", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/master/categories/2", strings.NewReader(
			`{"actor_id":7,"actor_name":"Budi","ip_address":"203.0.113.10","user_agent":"test"}`,
		))
		request.Header.Set("Authorization", "Bearer internal-test-key")
		response := httptest.NewRecorder()
		NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)
		if response.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusConflict, response.Body.String())
		}
		if !strings.Contains(response.Body.String(), `"ticket_count":1`) {
			t.Fatalf("body = %q, want usage conflict", response.Body.String())
		}
	})
}

func TestAdminTicketUpdateRequiresInternalAPIKeyAndUpdatesThroughStore(t *testing.T) {
	var called bool
	store := ticketStoreStub{
		adminUpdate: func(_ context.Context, ticketID int64, input repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			called = true
			if ticketID != 42 || input.ActorID != 7 || input.StatusID != 3 || input.ActorType != "IT Staff" {
				t.Errorf("update arguments = ticket %d, input %+v", ticketID, input)
			}
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tickets/42", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"IT Staff",
		"status_id":3,
		"priority_id":null,
		"department_id":null,
		"department_id_provided":true,
		"pic_id":7,
		"resolution_notes":null,
		"note":"Sudah diperiksa",
		"lock_minutes":30
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !called {
		t.Fatal("ticket store was not called")
	}
	if !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261117-0001"`) {
		t.Fatalf("body = %q, want updated ticket number", response.Body.String())
	}
}

func TestAdminTicketUpdateRejectsInvalidInputBeforeStore(t *testing.T) {
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tickets/42", strings.NewReader(`{
		"actor_id":0,
		"actor_name":"",
		"actor_type":"Guest",
		"status_id":0,
		"lock_minutes":0
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		adminUpdate: func(context.Context, int64, repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			t.Fatal("ticket store called for invalid input")
			return repository.AdminTicketUpdateResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	for _, field := range []string{"actor_id", "actor_name", "actor_type", "status_id", "lock_minutes"} {
		if !strings.Contains(response.Body.String(), `"`+field+`"`) {
			t.Errorf("response body %q does not report %q", response.Body.String(), field)
		}
	}
}

func TestAdminTicketTakeOverRequiresInternalKeyAndSuperadminActor(t *testing.T) {
	var called bool
	store := ticketStoreStub{
		takeOver: func(_ context.Context, ticketID int64, input repository.TakeOverAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			called = true
			if ticketID != 42 || input.ActorID != 7 || input.ActorType != "Superadmin" {
				t.Errorf("takeover arguments = ticket %d, input %+v", ticketID, input)
			}
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/take-over", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"Superadmin"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !called || !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261117-0001"`) {
		t.Fatalf("takeover store call = %t, response = %q", called, response.Body.String())
	}
}

func TestAdminTicketReopenRequiresInternalKeyAndSuperadminActor(t *testing.T) {
	var called bool
	store := ticketStoreStub{
		reopen: func(_ context.Context, ticketID int64, input repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			called = true
			if ticketID != 42 || input.ActorID != 7 || input.ActorType != "Superadmin" ||
				input.Note != "Masalah muncul kembali" || input.IPAddress != "203.0.113.10" {
				t.Errorf("reopen arguments = ticket %d, input %+v", ticketID, input)
			}
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/reopen", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"Superadmin",
		"note":"Masalah muncul kembali",
		"ip_address":"203.0.113.10"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !called || !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261117-0001"`) {
		t.Fatalf("reopen store call = %t, response = %q", called, response.Body.String())
	}
}

func TestAdminTicketReopenRejectsInvalidInputBeforeStore(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/reopen", strings.NewReader(`{
		"actor_id":0,
		"actor_name":"",
		"actor_type":"IT Staff",
		"note":"Masalah muncul kembali"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		reopen: func(context.Context, int64, repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			t.Fatal("ticket store called for invalid reopen")
			return repository.AdminTicketUpdateResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"actor_id"`) {
		t.Fatalf("body = %q, want actor validation error", response.Body.String())
	}
}

func TestAdminTicketReopenRejectsLongNoteBeforeStore(t *testing.T) {
	body := `{"actor_id":7,"actor_name":"Budi","actor_type":"Superadmin","note":"` +
		strings.Repeat("x", 2001) + `"}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/reopen", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		reopen: func(context.Context, int64, repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			t.Fatal("ticket store called for overlong reopen note")
			return repository.AdminTicketUpdateResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"note"`) {
		t.Fatalf("body = %q, want note validation error", response.Body.String())
	}
}

func TestAdminTicketReopenReturnsConflictWhenTicketIsNotResolved(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/reopen", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"Superadmin"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		reopen: func(context.Context, int64, repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			return repository.AdminTicketUpdateResult{}, fmt.Errorf(
				"%w: Hanya tiket yang sudah diselesaikan yang dapat dibuka kembali.",
				repository.ErrAdminTicketDenied,
			)
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusConflict, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "Hanya tiket yang sudah diselesaikan") {
		t.Fatalf("body = %q, want actionable reopen conflict", response.Body.String())
	}
}

func TestAdminTicketResolveRequiresInternalKeyAndPersistsProofMetadata(t *testing.T) {
	var called bool
	store := ticketStoreStub{
		resolve: func(_ context.Context, ticketID int64, input repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			called = true
			if ticketID != 42 || input.ActorID != 7 || input.ActorType != "IT Staff" ||
				input.LockMinutes != 30 || input.ResolutionNotes == nil ||
				*input.ResolutionNotes != "Koneksi sudah normal." ||
				input.Proof == nil || input.Proof.Path != "ticket-proofs/42/7d4a9f29-ef30-40d0-a23a-fd83d6c6d0a1.jpg" {
				t.Errorf("resolve arguments = ticket %d, input %+v", ticketID, input)
			}
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff",
		"ip_address":"203.0.113.10",
		"resolution_notes":"Koneksi sudah normal.",
		"lock_minutes":30,
		"proof":{
			"disk":"local",
			"path":"ticket-proofs/42/7d4a9f29-ef30-40d0-a23a-fd83d6c6d0a1.jpg",
			"original_name":"bukti.jpg",
			"mime_type":"image/jpeg",
			"size_bytes":2048,
			"checksum":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		}
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !called || !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261117-0001"`) {
		t.Fatalf("resolve store call = %t, response = %q", called, response.Body.String())
	}
}

func TestAdminTicketResolveRejectsUnsafeProofMetadataBeforeStore(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff",
		"lock_minutes":30,
		"proof":{
			"disk":"local",
			"path":"ticket-proofs/99/../../private.jpg",
			"original_name":"bukti.jpg",
			"mime_type":"image/jpeg",
			"size_bytes":2048
		}
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		resolve: func(context.Context, int64, repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			t.Fatal("ticket store called for unsafe proof metadata")
			return repository.AdminTicketUpdateResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"proof_photo"`) {
		t.Fatalf("body = %q, want proof validation error", response.Body.String())
	}
}

func TestAdminTicketResolveReturnsConflictWithoutExposingRepositoryErrors(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff",
		"lock_minutes":30
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		resolve: func(context.Context, int64, repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			return repository.AdminTicketUpdateResult{}, fmt.Errorf(
				"%w: Tiket sedang ditangani petugas lain.",
				repository.ErrAdminTicketDenied,
			)
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusConflict, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "Tiket sedang ditangani petugas lain") ||
		strings.Contains(response.Body.String(), "ticket update denied") {
		t.Fatalf("body = %q, want an actionable public conflict message", response.Body.String())
	}
}

func TestAdminTicketResolveRequiresInternalAPIKey(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff",
		"lock_minutes":30
	}`))
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		resolve: func(context.Context, int64, repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			t.Fatal("ticket store called without internal API key")
			return repository.AdminTicketUpdateResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestAdminTicketResolveAllowsMissingOptionalProof(t *testing.T) {
	store := ticketStoreStub{
		resolve: func(_ context.Context, ticketID int64, input repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
			if ticketID != 42 || input.Proof != nil {
				t.Errorf("resolve arguments = ticket %d, proof %+v; want no proof", ticketID, input.Proof)
			}
			return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff",
		"lock_minutes":30
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
}

func TestAdminTicketDeleteRemovesProofFilesWithoutReturningPaths(t *testing.T) {
	storage := newTestProofStorage(t)
	proof, err := storage.Store(42, "proof.png", testPNG(t))
	if err != nil {
		t.Fatal(err)
	}
	var called bool
	store := ticketStoreStub{
		delete: func(_ context.Context, ticketID int64, input repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error) {
			called = true
			if ticketID != 42 || input.ActorID != 7 || input.ActorType != "Superadmin" {
				t.Errorf("delete arguments = ticket %d, input %+v", ticketID, input)
			}
			return repository.AdminTicketDeleteResult{
				TicketNumber: "TKT-20261117-0001",
				Attachments: []repository.DeletedTicketAttachment{{
					Disk: proof.Disk,
					Path: proof.Path,
				}},
			}, nil
		},
	}
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/tickets/42", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"Superadmin",
		"ip_address":"203.0.113.10"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()

	newRouter(store, "internal-test-key", nil, storage, nil).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !called || !strings.Contains(response.Body.String(), `"ticket_number":"TKT-20261117-0001"`) ||
		strings.Contains(response.Body.String(), "ticket-proofs/42/") {
		t.Fatalf("delete store call = %t, response = %q", called, response.Body.String())
	}
	if _, err := storage.Open(proof); err == nil {
		t.Fatal("proof file remains after ticket deletion")
	}
}

func TestAdminTicketDeleteRejectsNonSuperadminBeforeStore(t *testing.T) {
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/tickets/42", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Andi",
		"actor_type":"IT Staff"
	}`))
	request.Header.Set("Authorization", "Bearer internal-test-key")
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		delete: func(context.Context, int64, repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error) {
			t.Fatal("ticket store called for non-superadmin deletion")
			return repository.AdminTicketDeleteResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"actor_type"`) {
		t.Fatalf("body = %q, want actor_type validation error", response.Body.String())
	}
}

func TestAdminTicketDeleteRequiresInternalAPIKey(t *testing.T) {
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/tickets/42", strings.NewReader(`{
		"actor_id":7,
		"actor_name":"Budi",
		"actor_type":"Superadmin"
	}`))
	response := httptest.NewRecorder()
	store := ticketStoreStub{
		delete: func(context.Context, int64, repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error) {
			t.Fatal("ticket store called without internal API key")
			return repository.AdminTicketDeleteResult{}, nil
		},
	}

	NewRouterWithAPIKey(store, "internal-test-key").ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestPublicEndpointsEnforceRateLimits(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		create: func(context.Context, repository.CreateGuestTicketInput) (repository.TicketReceipt, error) {
			return repository.TicketReceipt{
				ID: 1, TicketNumber: "TKT-20261201-0001", Title: "Laptop issue",
				ReporterName: "Budi", CreatedAt: time.Now(),
			}, nil
		},
		readTicket: func(context.Context, string) (repository.PublicTicket, error) {
			return repository.PublicTicket{
				TicketNumber: "TKT-20261201-0001", Title: "Laptop issue",
			}, nil
		},
	})

	for attempt := 0; attempt < 10; attempt++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
			"reporter_name":"Budi","reporter_department":"TRL",
			"description":"Laptop tidak bisa menyala sejak pagi.","category_id":1
		}`))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("X-Helpdesk-Client-IP", "203.0.113.50")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create attempt %d status = %d, want 201", attempt+1, rec.Code)
		}
	}

	limitedCreate := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
		"reporter_name":"Budi","reporter_department":"TRL",
		"description":"Laptop tidak bisa menyala sejak pagi.","category_id":1
	}`))
	limitedCreate.RemoteAddr = "127.0.0.1:1234"
	limitedCreate.Header.Set("X-Helpdesk-Client-IP", "203.0.113.50")
	limitedCreateRec := httptest.NewRecorder()
	router.ServeHTTP(limitedCreateRec, limitedCreate)
	if limitedCreateRec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th create status = %d, want 429", limitedCreateRec.Code)
	}

	// Untrusted non-loopback caller cannot spoof X-Helpdesk-Client-IP to bypass rate limit.
	for attempt := 0; attempt < 20; attempt++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261201-0001", nil)
		req.RemoteAddr = "198.51.100.10:5000"
		req.Header.Set("X-Helpdesk-Client-IP", fmt.Sprintf("203.0.113.%d", attempt+10))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("read attempt %d status = %d, want 200", attempt+1, rec.Code)
		}
	}
	limitedRead := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/TKT-20261201-0001", nil)
	limitedRead.RemoteAddr = "198.51.100.10:5000"
	limitedRead.Header.Set("X-Helpdesk-Client-IP", "203.0.113.99")
	limitedReadRec := httptest.NewRecorder()
	router.ServeHTTP(limitedReadRec, limitedRead)
	if limitedReadRec.Code != http.StatusTooManyRequests {
		t.Fatalf("21st read status = %d, want 429", limitedReadRec.Code)
	}
}

func TestAppearanceColorsEndpointReturnsColorMaps(t *testing.T) {
	router := NewRouter(ticketStoreStub{
		appearanceColors: func(context.Context) (repository.AppearanceColors, error) {
			return repository.AppearanceColors{
				Status:       map[string]string{"Open": "#2563EB"},
				Priority:     map[string]string{"High": "#EA580C"},
				StatusByID:   map[int64]string{1: "#2563EB"},
				PriorityByID: map[int64]string{3: "#EA580C"},
			}, nil
		},
	})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/appearance/colors", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":{"Open":"#2563EB"}`) ||
		!strings.Contains(rec.Body.String(), `"priority_by_id":{"3":"#EA580C"}`) {
		t.Fatalf("unexpected colors response: %s", rec.Body.String())
	}
}

func TestCreateAdminMasterDataMapsValidationErrorsTo422(t *testing.T) {
	router := NewRouterWithAPIKey(ticketStoreStub{
		masterCreate: func(context.Context, string, repository.AdminMasterDataInput) (int64, error) {
			return 0, &repository.MasterDataValidationError{
				Errors: map[string]string{"name": "Nama kategori sudah terdaftar."},
			}
		},
	}, "internal-test-key")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/master/categories", strings.NewReader(`{
		"name":"NETWORK","actor_id":1,"actor_name":"Admin"
	}`))
	req.Header.Set("Authorization", "Bearer internal-test-key")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"Nama kategori sudah terdaftar."`) {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
