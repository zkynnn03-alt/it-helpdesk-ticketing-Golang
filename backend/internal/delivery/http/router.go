package http

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"it-helpdesk-ticketing-golang/backend/internal/broadcast"
	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type TicketStore interface {
	GetActiveCategories(context.Context) ([]repository.Category, error)
	GetPublicTicket(context.Context, string) (repository.PublicTicket, error)
	GetTicketSuccessReceipt(context.Context, string) (repository.TicketSuccessReceipt, error)
	SearchPublicTickets(context.Context, string, int, int) (repository.PublicTicketSearch, error)
	CreateGuestTicket(context.Context, repository.CreateGuestTicketInput) (repository.TicketReceipt, error)
	GetAdminDashboard(context.Context) (repository.AdminDashboard, error)
	GetAdminReport(context.Context, string, string) (repository.AdminReport, error)
	ExportAdminReport(context.Context, string, string, string) ([]byte, error)
	ListAdminMasterData(context.Context, string) (any, error)
	CreateAdminMasterData(context.Context, string, repository.AdminMasterDataInput) (int64, error)
	UpdateAdminMasterData(context.Context, string, int64, repository.AdminMasterDataInput) error
	DeleteAdminMasterData(context.Context, string, int64, repository.AdminMasterDataInput) (repository.AdminMasterDataDeleteResult, error)
	ListAdminTickets(context.Context, map[string]string, int, int) (repository.AdminTicketPage, error)
	ListAdminActivityLogs(context.Context, map[string]string, int, int) (repository.AdminActivityLogPage, error)
	ListAdminNotifications(context.Context, int64, int, int) (repository.AdminNotificationPage, error)
	UnreadAdminNotificationCount(context.Context, int64) (int64, error)
	MarkAdminNotificationAsRead(context.Context, int64, string) error
	MarkAllAdminNotificationsAsRead(context.Context, int64) error
	GetAdminTicketCreateOptions(context.Context) (repository.AdminTicketCreateOptions, error)
	GetAdminTicket(context.Context, int64, repository.AuthenticatedUser) (repository.AdminTicketDetail, error)
	GetAdminTicketProofFile(context.Context, int64, int64) (repository.AdminTicketProofFile, error)
	CreateAdminTicket(context.Context, repository.CreateAdminTicketInput) (repository.AdminTicketCreateResult, error)
	UpdateAdminTicket(context.Context, int64, repository.UpdateAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	TakeOverAdminTicket(context.Context, int64, repository.TakeOverAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	ReopenAdminTicket(context.Context, int64, repository.ReopenAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	ResolveAdminTicket(context.Context, int64, repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error)
	DeleteAdminTicket(context.Context, int64, repository.DeleteAdminTicketInput) (repository.AdminTicketDeleteResult, error)
}

type Handler struct {
	tickets           TicketStore
	apiKey            string
	auth              *authHandler
	proofs            ProofStorage
	events             TicketEventPublisher
	passwordResetMail PasswordResetMailer
	publicCreateLimit loginLimiter
	publicReadLimit   loginLimiter
}

type TicketEventPublisher interface {
	Publish(context.Context, broadcast.Event) error
}

type adminPermissionStore interface {
	ListAdminPermissions(context.Context, int, int) (repository.AdminPermissionPage, error)
}

type appearanceColorStore interface {
	GetAppearanceColors(context.Context) (repository.AppearanceColors, error)
}

type adminRBACStore interface {
	ListAdminRBACRoles(context.Context) ([]repository.AdminRBACRole, error)
	ListAdminRBACPermissions(context.Context) ([]repository.AdminPermission, error)
	ListAdminRBACUsers(context.Context, string, string, int, int) (repository.AdminRBACPage[repository.AdminRBACUser], error)
	GetAdminRBACUser(context.Context, int64) (repository.AdminRBACUser, error)
	CreateAdminRBACUser(context.Context, repository.AdminRBACUserInput, repository.AdminRBACActor) (repository.AdminRBACUser, error)
	UpdateAdminRBACUser(context.Context, int64, repository.AdminRBACUserInput, repository.AdminRBACActor) (repository.AdminRBACUser, error)
	DeleteAdminRBACUser(context.Context, int64, repository.AdminRBACActor) (string, error)
	ListAdminRBACRolePage(context.Context, string, int, int) (repository.AdminRBACPage[repository.AdminRBACRole], error)
	GetAdminRBACRole(context.Context, int64) (repository.AdminRBACRole, error)
	CreateAdminRBACRole(context.Context, repository.AdminRBACRoleInput, repository.AdminRBACActor) (repository.AdminRBACRole, error)
	UpdateAdminRBACRole(context.Context, int64, repository.AdminRBACRoleInput, repository.AdminRBACActor) (repository.AdminRBACRole, error)
	DeleteAdminRBACRole(context.Context, int64, repository.AdminRBACActor) (string, error)
}

var ticketNumberPattern = regexp.MustCompile(`^TKT-[0-9]{8}-[0-9]{4,}$`)

type ticketAdminIdentityKey struct{}

func NewRouter(tickets TicketStore) http.Handler {
	return NewRouterWithAPIKey(tickets, "")
}

func NewRouterWithAPIKey(tickets TicketStore, apiKey string) http.Handler {
	return newRouter(tickets, apiKey, nil, nil, nil)
}

func NewRouterWithAuth(tickets TicketStore, apiKey string, users AuthStore, sessions SessionStore, config AuthConfig) http.Handler {
	return newRouter(tickets, apiKey, newAuthHandler(users, sessions, config), nil, nil)
}

func NewRouterWithAuthAndProofStorage(
	tickets TicketStore,
	apiKey string,
	users AuthStore,
	sessions SessionStore,
	proofs ProofStorage,
	config AuthConfig,
) http.Handler {
	return newRouter(tickets, apiKey, newAuthHandler(users, sessions, config), proofs, nil)
}

func NewRouterWithAuthProofAndEventPublisher(
	tickets TicketStore,
	apiKey string,
	users AuthStore,
	sessions SessionStore,
	proofs ProofStorage,
	config AuthConfig,
	events TicketEventPublisher,
) http.Handler {
	return newRouter(tickets, apiKey, newAuthHandler(users, sessions, config), proofs, events, nil)
}

func NewRouterWithAuthProofEventPublisherAndPasswordResetMailer(
	tickets TicketStore,
	apiKey string,
	users AuthStore,
	sessions SessionStore,
	proofs ProofStorage,
	config AuthConfig,
	events TicketEventPublisher,
	passwordResetMail PasswordResetMailer,
) http.Handler {
	return newRouter(tickets, apiKey, newAuthHandler(users, sessions, config), proofs, events, passwordResetMail)
}

func newRouter(
	tickets TicketStore,
	apiKey string,
	auth *authHandler,
	proofs ProofStorage,
	events TicketEventPublisher,
	passwordResetMail ...PasswordResetMailer,
) http.Handler {
	handler := &Handler{
		tickets: tickets,
		apiKey:  apiKey,
		auth:    auth,
		proofs:  proofs,
		events:  events,
		publicCreateLimit: loginLimiter{
			attempts: make(map[string]loginAttempt),
			now:      time.Now,
		},
		publicReadLimit: loginLimiter{
			attempts: make(map[string]loginAttempt),
			now:      time.Now,
		},
	}
	if len(passwordResetMail) > 0 {
		handler.passwordResetMail = passwordResetMail[0]
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", health)
	if auth != nil {
		mux.HandleFunc("POST /api/v1/auth/login", auth.login)
		mux.HandleFunc("GET /api/v1/auth/session", auth.currentSession)
		mux.HandleFunc("POST /api/v1/auth/logout", auth.logout)
		mux.HandleFunc("POST /api/v1/auth/password-reset/request", handler.requestPasswordResetLink)
		mux.HandleFunc("POST /api/v1/auth/password-reset/reset", handler.resetPassword)
	}
	mux.HandleFunc("GET /api/v1/categories", handler.getActiveCategories)
	mux.HandleFunc("GET /api/v1/appearance/colors", handler.getAppearanceColors)
	mux.HandleFunc("GET /api/v1/admin/dashboard", handler.getAdminDashboard)
	mux.HandleFunc("GET /api/v1/admin/activity-logs", handler.listAdminActivityLogs)
	mux.HandleFunc("GET /api/v1/admin/permissions", handler.listAdminPermissions)
	mux.HandleFunc("GET /api/v1/admin/users", handler.listAdminRBACUsers)
	mux.HandleFunc("GET /api/v1/admin/users/role-options", handler.listAdminRBACRoles)
	mux.HandleFunc("GET /api/v1/admin/users/{userID}", handler.getAdminRBACUser)
	mux.HandleFunc("POST /api/v1/admin/users", handler.createAdminRBACUser)
	mux.HandleFunc("PUT /api/v1/admin/users/{userID}", handler.updateAdminRBACUser)
	mux.HandleFunc("DELETE /api/v1/admin/users/{userID}", handler.deleteAdminRBACUser)
	mux.HandleFunc("GET /api/v1/admin/roles", handler.listAdminRBACRolesPage)
	mux.HandleFunc("GET /api/v1/admin/roles/permission-options", handler.listAdminRBACPermissions)
	mux.HandleFunc("GET /api/v1/admin/roles/{roleID}", handler.getAdminRBACRole)
	mux.HandleFunc("POST /api/v1/admin/roles", handler.createAdminRBACRole)
	mux.HandleFunc("PUT /api/v1/admin/roles/{roleID}", handler.updateAdminRBACRole)
	mux.HandleFunc("DELETE /api/v1/admin/roles/{roleID}", handler.deleteAdminRBACRole)
	mux.HandleFunc("GET /api/v1/admin/notifications", handler.listAdminNotifications)
	mux.HandleFunc("GET /api/v1/admin/notifications/unread-count", handler.unreadAdminNotificationCount)
	mux.HandleFunc("PATCH /api/v1/admin/notifications/{notificationID}/read", handler.markAdminNotificationAsRead)
	mux.HandleFunc("PATCH /api/v1/admin/notifications/read-all", handler.markAllAdminNotificationsAsRead)
	mux.HandleFunc("GET /api/v1/admin/reports", handler.getAdminReport)
	mux.HandleFunc("GET /api/v1/admin/reports/export", handler.exportAdminReport)
	mux.HandleFunc("GET /api/v1/admin/master/{resource}", handler.listAdminMasterData)
	mux.HandleFunc("POST /api/v1/admin/master/{resource}", handler.createAdminMasterData)
	mux.HandleFunc("PUT /api/v1/admin/master/{resource}/{id}", handler.updateAdminMasterData)
	mux.HandleFunc("DELETE /api/v1/admin/master/{resource}/{id}", handler.deleteAdminMasterData)
	mux.HandleFunc("GET /api/v1/admin/tickets", handler.listAdminTickets)
	mux.HandleFunc("GET /api/v1/admin/tickets/options", handler.getAdminTicketCreateOptions)
	mux.HandleFunc("GET /api/v1/admin/tickets/{ticketID}", handler.getAdminTicket)
	mux.HandleFunc("GET /api/v1/admin/tickets/{ticketID}/attachments/{attachmentID}", handler.getAdminTicketProofFile)
	mux.HandleFunc("POST /api/v1/admin/tickets", handler.createAdminTicket)
	mux.HandleFunc("POST /api/v1/admin/tickets/{ticketID}/take-over", handler.takeOverAdminTicket)
	mux.HandleFunc("POST /api/v1/admin/tickets/{ticketID}/reopen", handler.reopenAdminTicket)
	mux.HandleFunc("POST /api/v1/admin/tickets/{ticketID}/resolve", handler.resolveAdminTicket)
	mux.HandleFunc("DELETE /api/v1/admin/tickets/{ticketID}", handler.deleteAdminTicket)
	mux.HandleFunc("PUT /api/v1/admin/tickets/{ticketID}", handler.updateAdminTicket)
	mux.HandleFunc("GET /api/v1/tickets", handler.searchPublicTickets)
	mux.HandleFunc("POST /api/v1/tickets", handler.createGuestTicket)
	mux.HandleFunc("GET /api/v1/tickets/{ticketNumber}/receipt", handler.getTicketSuccessReceipt)
	mux.HandleFunc("GET /api/v1/tickets/{ticketNumber}", handler.getPublicTicket)

	if auth != nil {
		return handler.requireAdminIdentity(mux)
	}
	return mux
}

type adminNotificationActor struct {
	UserID int64 `json:"user_id"`
}

func (h *Handler) unreadAdminNotificationCount(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	userID, ok := notificationActorID(r.URL.Query().Get("user_id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_user_id"})
		return
	}
	count, err := h.tickets.UnreadAdminNotificationCount(r.Context(), userID)
	if err != nil {
		slog.Error("count unread admin notifications", "user_id", userID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"unread_count": count})
}

func (h *Handler) listAdminNotifications(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	userID, ok := notificationActorID(r.URL.Query().Get("user_id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_user_id"})
		return
	}
	page := 1
	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil || parsedPage < 1 || parsedPage > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_page"})
			return
		}
		page = parsedPage
	}
	result, err := h.tickets.ListAdminNotifications(r.Context(), userID, page, 20)
	if err != nil {
		slog.Error("list admin notifications", "user_id", userID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notifications": result,
		"unread_count":  result.UnreadCount,
	})
}

func (h *Handler) markAdminNotificationAsRead(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	var actor adminNotificationActor
	if !decodeInternalJSON(w, r, &actor) || actor.UserID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_user_id"})
		return
	}
	if user := authenticatedAdminUser(r); user.ID > 0 {
		actor.UserID = user.ID
	}
	notificationID := r.PathValue("notificationID")
	if !repository.ValidNotificationID(notificationID) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "notification_not_found"})
		return
	}
	if err := h.tickets.MarkAdminNotificationAsRead(r.Context(), actor.UserID, notificationID); err != nil {
		if errors.Is(err, repository.ErrAdminNotificationNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "notification_not_found"})
			return
		}
		slog.Error("mark admin notification as read", "user_id", actor.UserID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) markAllAdminNotificationsAsRead(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	var actor adminNotificationActor
	if !decodeInternalJSON(w, r, &actor) || actor.UserID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_user_id"})
		return
	}
	if user := authenticatedAdminUser(r); user.ID > 0 {
		actor.UserID = user.ID
	}
	if err := h.tickets.MarkAllAdminNotificationsAsRead(r.Context(), actor.UserID); err != nil {
		slog.Error("mark all admin notifications as read", "user_id", actor.UserID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func notificationActorID(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func (h *Handler) listAdminActivityLogs(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	filters := make(map[string]string)
	for _, key := range []string{"keyword", "user_id", "action", "date_from", "date_to"} {
		filters[key] = r.URL.Query().Get(key)
	}
	page := 1
	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil || parsedPage < 1 || parsedPage > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_page"})
			return
		}
		page = parsedPage
	}

	result, err := h.tickets.ListAdminActivityLogs(r.Context(), filters, page, 20)
	if err != nil {
		slog.Error("list admin activity logs", "error", err)
		if errors.Is(err, repository.ErrInvalidAdminActivityLogFilter) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_activity_log_filters"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"logs": map[string]any{
			"data":  result.Data,
			"links": repository.AdminActivityLogPaginationLinks(filters, result.Page, result.LastPage),
			"total": result.Total,
			"from":  result.From,
			"to":    result.To,
		},
		"users":   result.Users,
		"actions": result.Actions,
	})
}

func (h *Handler) listAdminPermissions(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminPermission(w, r, "view activity log") {
		return
	}
	store, ok := h.tickets.(adminPermissionStore)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	page := 1
	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil || parsedPage < 1 || parsedPage > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_page"})
			return
		}
		page = parsedPage
	}

	result, err := store.ListAdminPermissions(r.Context(), page, 15)
	if err != nil {
		slog.Error("list admin permissions", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":  result.Data,
		"links": repository.AdminPermissionPaginationLinks(result.Page, result.LastPage),
		"total": result.Total,
		"from":  result.From,
		"to":    result.To,
	})
}

func (h *Handler) getAdminDashboard(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	result, err := h.tickets.GetAdminDashboard(r.Context())
	if err != nil {
		slog.Error("get admin dashboard", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) getAdminReport(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	result, err := h.tickets.GetAdminReport(r.Context(), r.URL.Query().Get("date_from"), r.URL.Query().Get("date_to"))
	if err != nil {
		slog.Error("get admin report", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) exportAdminReport(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	data, err := h.tickets.ExportAdminReport(
		r.Context(),
		r.URL.Query().Get("date_from"),
		r.URL.Query().Get("date_to"),
		r.URL.Query().Get("printed_at"),
	)
	if err != nil {
		slog.Error("export admin report", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Error("write admin report CSV", "error", err)
	}
}

func (h *Handler) listAdminMasterData(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	resource := r.PathValue("resource")
	if !repository.IsAdminMasterDataResource(resource) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	items, err := h.tickets.ListAdminMasterData(r.Context(), resource)
	if err != nil {
		slog.Error("list admin master data", "resource", resource, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) createAdminMasterData(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	resource := r.PathValue("resource")
	if !repository.IsAdminMasterDataResource(resource) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	var input repository.AdminMasterDataInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyAdminMasterActor(r, &input)
	if validationErrors := repository.ValidateAdminMasterData(resource, input, false); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}
	id, err := h.tickets.CreateAdminMasterData(r.Context(), resource, input)
	if err != nil {
		var validationErr *repository.MasterDataValidationError
		if errors.As(err, &validationErr) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErr.Errors})
			return
		}
		slog.Error("create admin master data", "resource", resource, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *Handler) updateAdminMasterData(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	resource := r.PathValue("resource")
	if !repository.IsAdminMasterDataResource(resource) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	var input repository.AdminMasterDataInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyAdminMasterActor(r, &input)
	if validationErrors := repository.ValidateAdminMasterData(resource, input, true); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}
	if err := h.tickets.UpdateAdminMasterData(r.Context(), resource, id, input); err != nil {
		var validationErr *repository.MasterDataValidationError
		if errors.As(err, &validationErr) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErr.Errors})
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
			return
		}
		slog.Error("update admin master data", "resource", resource, "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeInternalJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	return decodeInternalJSONLimit(w, r, target, 16<<10)
}

func decodeInternalJSONLimit(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return false
	}
	return errors.Is(decoder.Decode(&struct{}{}), io.EOF)
}

func (h *Handler) deleteAdminMasterData(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	resource := r.PathValue("resource")
	if !repository.IsAdminMasterDataResource(resource) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
		return
	}
	var input repository.AdminMasterDataInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyAdminMasterActor(r, &input)
	if validationErrors := repository.ValidateAdminMasterActor(input); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}
	result, err := h.tickets.DeleteAdminMasterData(r.Context(), resource, id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "master_data_not_found"})
			return
		}
		slog.Error("delete admin master data", "resource", resource, "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	if result.TicketCount > 0 {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":        "master_data_in_use",
			"name":         result.Name,
			"ticket_count": result.TicketCount,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "name": result.Name})
}

func (h *Handler) listAdminTickets(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	filters := make(map[string]string)
	for _, key := range []string{
		"keyword", "status_id", "priority_id", "category_id", "department_id",
		"pic_id", "reporter_name", "date_from", "date_to",
	} {
		filters[key] = r.URL.Query().Get(key)
	}
	page := 1
	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil || parsedPage < 1 || parsedPage > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_page"})
			return
		}
		page = parsedPage
	}

	result, err := h.tickets.ListAdminTickets(r.Context(), filters, page, 15)
	if err != nil {
		slog.Error("list admin tickets", "error", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_filters"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":  result.Data,
		"links": repository.AdminTicketPaginationLinks(filters, result.Page, result.LastPage),
		"total": result.Total,
		"from":  result.From,
		"to":    result.To,
	})
}

func (h *Handler) getAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}
	user, _ := r.Context().Value(ticketAdminIdentityKey{}).(repository.AuthenticatedUser)
	if user.ID == 0 && h.validInternalAPIKey(r) && r.URL.Query().Get("actor_id") != "" {
		actorID, err := strconv.ParseInt(r.URL.Query().Get("actor_id"), 10, 64)
		if err != nil || actorID < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_actor_id"})
			return
		}
		if h.auth == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "authentication_not_configured"})
			return
		}
		user, err = h.auth.users.GetUser(r.Context(), actorID)
		if err != nil {
			slog.Error("load admin ticket detail actor", "actor_id", actorID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
			return
		}
	}
	result, err := h.tickets.GetAdminTicket(r.Context(), ticketID, user)
	if errors.Is(err, repository.ErrAdminTicketNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		return
	}
	if err != nil {
		slog.Error("get admin ticket", "ticket_id", ticketID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) getAdminTicketProofFile(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin", "IT Staff") {
		return
	}
	if h.tickets == nil || h.proofs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ticket_proof_storage_not_configured"})
		return
	}

	ticketID, ticketErr := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	attachmentID, attachmentErr := strconv.ParseInt(r.PathValue("attachmentID"), 10, 64)
	if ticketErr != nil || attachmentErr != nil || ticketID < 1 || attachmentID < 1 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_proof_not_found"})
		return
	}

	proof, err := h.tickets.GetAdminTicketProofFile(r.Context(), ticketID, attachmentID)
	if errors.Is(err, repository.ErrAdminTicketProofNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_proof_not_found"})
		return
	}
	if err != nil {
		slog.Error("get admin ticket proof metadata", "ticket_id", ticketID, "attachment_id", attachmentID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	switch proof.MIMEType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		slog.Error("admin ticket proof has unsupported MIME type", "ticket_id", ticketID, "attachment_id", attachmentID)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid_ticket_proof"})
		return
	}
	file, err := h.proofs.Open(repository.ResolutionProof{Disk: proof.Disk, Path: proof.Path})
	if err != nil {
		slog.Error("open admin ticket proof file", "ticket_id", ticketID, "attachment_id", attachmentID, "error", err)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_proof_not_found"})
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", proof.MIMEType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": proof.OriginalName}))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := io.Copy(w, file); err != nil {
		slog.Error("write admin ticket proof response", "ticket_id", ticketID, "attachment_id", attachmentID, "error", err)
	}
}

func (h *Handler) getAdminTicketCreateOptions(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin", "IT Staff") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	result, err := h.tickets.GetAdminTicketCreateOptions(r.Context())
	if err != nil {
		slog.Error("get admin ticket create options", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) createAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin", "IT Staff") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	var input repository.CreateAdminTicketInput
	if !decodeInternalJSONLimit(w, r, &input, 64<<10) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if validationErrors := repository.ValidateAdminTicketCreate(input); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	result, err := h.tickets.CreateAdminTicket(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrInvalidAdminTicketCreate):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"ticket": "Data tiket tidak valid."},
			})
		case errors.Is(err, repository.ErrCategoryUnavailable):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"category_id": "Pilih kategori kendala yang aktif."},
			})
		case errors.Is(err, repository.ErrNoTicketStatus):
			writeJSON(w, http.StatusConflict, map[string]string{
				"message": "Belum ada status tiket yang tersedia. Tambahkan status terlebih dahulu.",
			})
		case errors.Is(err, repository.ErrAdminTicketDenied):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrAdminTicketDenied.Error()+":",
			))
			writeJSON(w, http.StatusForbidden, map[string]string{"message": message})
		default:
			slog.Error("create admin ticket", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	h.publishTicketEvent(r.Context(), broadcast.Event{
		Name:    "NewTicketNotification",
		UserIDs: result.NotifiableUserIDs,
		Payload: map[string]any{
			"ticket_id":     result.ID,
			"ticket_number": result.TicketNumber,
			"title":         result.Title,
			"reporter_name": result.ReporterName,
			"unread_count":  result.UnreadCount,
			"action":        "new_ticket",
		},
	})
	writeJSON(w, http.StatusCreated, result)
}

func (h *Handler) takeOverAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input repository.TakeOverAdminTicketInput
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if input.ActorID < 1 || strings.TrimSpace(input.ActorName) == "" ||
		len([]rune(input.ActorName)) > 100 || input.ActorType != "Superadmin" ||
		len(input.IPAddress) > 45 || len(input.UserAgent) > 4096 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"actor_id": "Pengguna yang mengambil alih lock tidak valid."},
		})
		return
	}

	result, err := h.tickets.TakeOverAdminTicket(r.Context(), ticketID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAdminTicketNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		case errors.Is(err, repository.ErrAdminTicketDenied):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrAdminTicketDenied.Error()+":",
			))
			writeJSON(w, http.StatusConflict, map[string]string{"message": message})
		default:
			slog.Error("take over admin ticket lock", "ticket_id", ticketID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) reopenAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	input, validationErrors, err := decodeAdminTicketReopen(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if validationErrors == nil {
		validationErrors = make(map[string]string)
	}
	if input.ActorID < 1 {
		validationErrors["actor_id"] = "Pengguna yang membuka kembali tiket tidak valid."
	}
	if strings.TrimSpace(input.ActorName) == "" || len([]rune(input.ActorName)) > 100 {
		validationErrors["actor_name"] = "Nama pengguna tidak valid."
	}
	if input.ActorType != "Superadmin" {
		validationErrors["actor_type"] = "Hanya Superadmin yang dapat membuka kembali tiket."
	}
	if len([]rune(input.Note)) > 2000 {
		validationErrors["note"] = "Catatan maksimal 2000 karakter."
	}
	if len(input.IPAddress) > 45 {
		validationErrors["ip_address"] = "Alamat IP tidak valid."
	}
	if len(input.UserAgent) > 4096 {
		validationErrors["user_agent"] = "Informasi browser terlalu panjang."
	}
	if len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	result, err := h.tickets.ReopenAdminTicket(r.Context(), ticketID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAdminTicketNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		case errors.Is(err, repository.ErrAdminTicketDenied):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrAdminTicketDenied.Error()+":",
			))
			writeJSON(w, http.StatusConflict, map[string]string{"message": message})
		default:
			slog.Error("reopen admin ticket", "ticket_id", ticketID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) resolveAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin", "IT Staff") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}
	maxRequestBytes := int64(64 << 10)
	if h.proofs != nil {
		maxRequestBytes += h.proofs.MaxBytes()
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	input, storedProof, ok := h.decodeAdminTicketResolution(w, r, ticketID)
	if !ok {
		return
	}
	proofCommitted := false
	defer func() {
		if storedProof != nil && !proofCommitted {
			if err := h.proofs.Delete(*storedProof); err != nil {
				slog.Error("remove uncommitted ticket proof", "ticket_id", ticketID, "path", storedProof.Path, "error", err)
			}
		}
	}()
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if validationErrors := repository.ValidateAdminTicketResolution(ticketID, input); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	result, err := h.tickets.ResolveAdminTicket(r.Context(), ticketID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAdminTicketNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		case errors.Is(err, repository.ErrAdminTicketDenied):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrAdminTicketDenied.Error()+":",
			))
			writeJSON(w, http.StatusConflict, map[string]string{"message": message})
		case errors.Is(err, repository.ErrInvalidTicketResolution):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"resolution": "Data penyelesaian tiket tidak valid."},
			})
		default:
			slog.Error("resolve admin ticket", "ticket_id", ticketID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	proofCommitted = storedProof != nil
	h.publishTicketEvent(r.Context(), broadcast.Event{
		Name:    `App\Events\TicketResolvedBroadcastEvent`,
		UserIDs: result.NotifiableUserIDs,
		Payload: map[string]any{
			"ticket_id":     result.ID,
			"ticket_number": result.TicketNumber,
			"title":         result.Title,
			"resolved_by":   input.ActorName,
			"type":          "ticket_resolved",
		},
	})

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) publishTicketEvent(ctx context.Context, event broadcast.Event) {
	if h.events == nil || len(event.UserIDs) == 0 {
		return
	}
	if err := h.events.Publish(ctx, event); err != nil {
		slog.Error("publish ticket event",
			"event", event.Name,
			"ticket_id", event.Payload["ticket_id"],
			"error", err,
		)
	}
}

func (h *Handler) deleteAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input repository.DeleteAdminTicketInput
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if validationErrors := repository.ValidateAdminTicketDelete(ticketID, input); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	result, err := h.tickets.DeleteAdminTicket(r.Context(), ticketID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAdminTicketNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		case errors.Is(err, repository.ErrInvalidTicketDelete):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"ticket": "Data penghapusan tiket tidak valid."},
			})
		default:
			slog.Error("delete admin ticket", "ticket_id", ticketID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	if h.proofs != nil {
		for _, attachment := range result.Attachments {
			if err := h.proofs.Delete(repository.ResolutionProof{
				Disk: attachment.Disk,
				Path: attachment.Path,
			}); err != nil {
				slog.Error("delete admin ticket proof file", "ticket_id", ticketID, "error", err)
			}
		}
	} else if len(result.Attachments) > 0 {
		slog.Error("ticket proof storage is not configured for deleted ticket", "ticket_id", ticketID)
	}
	writeJSON(w, http.StatusOK, map[string]string{"ticket_number": result.TicketNumber})
}

func (h *Handler) updateAdminTicket(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdminTickets(w, r, "Superadmin", "IT Staff") {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticketID, err := strconv.ParseInt(r.PathValue("ticketID"), 10, 64)
	if err != nil || ticketID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_id"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	input, validationErrors, err := decodeAdminTicketUpdate(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	applyTicketAdminActor(r, &input.ActorID, &input.ActorName, &input.ActorType, &input.IPAddress, &input.UserAgent)
	if validationErrors == nil {
		validationErrors = make(map[string]string)
	}
	for field, message := range repository.ValidateAdminTicketUpdate(input) {
		validationErrors[field] = message
	}
	if len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	result, err := h.tickets.UpdateAdminTicket(r.Context(), ticketID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrAdminTicketNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
		case errors.Is(err, repository.ErrAdminTicketDenied):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrAdminTicketDenied.Error()+":",
			))
			writeJSON(w, http.StatusConflict, map[string]string{"message": message})
		case errors.Is(err, repository.ErrInvalidTicketUpdate):
			message := strings.TrimSpace(strings.TrimPrefix(
				err.Error(),
				repository.ErrInvalidTicketUpdate.Error()+":",
			))
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"status_id": message},
			})
		default:
			slog.Error("update admin ticket", "ticket_id", ticketID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) authorizeInternal(w http.ResponseWriter, r *http.Request) bool {
	if h.apiKey == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "internal_api_not_configured"})
		return false
	}
	if !h.validInternalAPIKey(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return false
	}
	return true
}

func (h *Handler) validInternalAPIKey(r *http.Request) bool {
	if h.apiKey == "" {
		return false
	}
	authorization := r.Header.Get("Authorization")
	providedKey, found := strings.CutPrefix(authorization, "Bearer ")
	return found && subtle.ConstantTimeCompare([]byte(providedKey), []byte(h.apiKey)) == 1
}

func (h *Handler) authorizeAdminTickets(w http.ResponseWriter, r *http.Request, allowedRoles ...string) bool {
	if h.validInternalAPIKey(r) {
		return true
	}
	if h.auth == nil {
		if h.apiKey == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "internal_api_not_configured"})
		} else {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		}
		return false
	}

	user, session, ok := h.auth.authenticatedUser(w, r)
	if !ok {
		return false
	}
	if len(allowedRoles) > 0 && !userHasAnyRole(user, allowedRoles...) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
		!equalToken(r.Header.Get("X-CSRF-Token"), session.CSRFToken) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_token_mismatch"})
		return false
	}

	*r = *r.WithContext(context.WithValue(r.Context(), ticketAdminIdentityKey{}, user))
	return true
}

func (h *Handler) authorizeAdminPermission(w http.ResponseWriter, r *http.Request, permission string) bool {
	if h.validInternalAPIKey(r) {
		return true
	}
	if h.auth == nil {
		if h.apiKey == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "internal_api_not_configured"})
		} else {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		}
		return false
	}

	user, session, ok := h.auth.authenticatedUser(w, r)
	if !ok {
		return false
	}
	if !userHasPermission(user, permission) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
		!equalToken(r.Header.Get("X-CSRF-Token"), session.CSRFToken) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_token_mismatch"})
		return false
	}

	*r = *r.WithContext(context.WithValue(r.Context(), ticketAdminIdentityKey{}, user))
	return true
}

func (h *Handler) requireAdminIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/admin/") {
			next.ServeHTTP(w, r)
			return
		}

		if h.apiKey != "" && !h.authorizeInternal(w, r) {
			return
		}

		permission, roles, ok := adminPermissionForRequest(r)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "admin_endpoint_not_found"})
			return
		}
		if !h.authorizeAdminPermissionWithRoles(w, r, permission, roles...) {
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/v1/admin/notifications") {
			query := r.URL.Query()
			query.Set("user_id", strconv.FormatInt(authenticatedAdminUser(r).ID, 10))
			r.URL.RawQuery = query.Encode()
		}
		next.ServeHTTP(w, r)
	})
}

func adminPermissionForRequest(r *http.Request) (string, []string, bool) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/admin/")
	parts := strings.Split(path, "/")
	method := r.Method

	switch parts[0] {
	case "dashboard":
		return "view tickets", nil, method == http.MethodGet
	case "activity-logs", "permissions":
		return "view activity log", nil, method == http.MethodGet
	case "notifications":
		return "view notifications", nil, method == http.MethodGet || method == http.MethodPatch
	case "reports":
		return "view reports", nil, method == http.MethodGet
	case "master":
		return "manage master data", nil, method == http.MethodGet || method == http.MethodPost ||
			method == http.MethodPut || method == http.MethodDelete
	case "users":
		return "manage users", nil, method == http.MethodGet || method == http.MethodPost ||
			method == http.MethodPut || method == http.MethodDelete
	case "roles":
		return "manage roles", nil, method == http.MethodGet || method == http.MethodPost ||
			method == http.MethodPut || method == http.MethodDelete
	case "tickets":
		if len(parts) == 1 {
			if method == http.MethodGet {
				return "view tickets", nil, true
			}
			if method == http.MethodPost {
				return "edit tickets", []string{"Superadmin", "IT Staff"}, true
			}
			return "", nil, false
		}
		if len(parts) == 2 && parts[1] == "options" {
			return "view tickets", nil, method == http.MethodGet
		}
		if len(parts) == 2 {
			switch method {
			case http.MethodGet:
				return "view tickets", nil, true
			case http.MethodPut:
				return "edit tickets", []string{"Superadmin", "IT Staff"}, true
			case http.MethodDelete:
				return "delete tickets", []string{"Superadmin"}, true
			default:
				return "", nil, false
			}
		}
		if len(parts) == 3 && method == http.MethodPost {
			switch parts[2] {
			case "take-over", "reopen":
				return "edit tickets", []string{"Superadmin"}, true
			case "resolve":
				return "edit tickets", []string{"Superadmin", "IT Staff"}, true
			}
		}
		if len(parts) == 4 && parts[2] == "attachments" {
			return "view tickets", []string{"Superadmin", "IT Staff"}, method == http.MethodGet
		}
	}
	return "", nil, false
}

func (h *Handler) authorizeAdminPermissionWithRoles(w http.ResponseWriter, r *http.Request, permission string, roles ...string) bool {
	if h.auth == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "authentication_not_configured"})
		return false
	}
	user, session, ok := h.auth.authenticatedUser(w, r)
	if !ok {
		return false
	}
	if !userHasPermission(user, permission) || (len(roles) > 0 && !userHasAnyRole(user, roles...)) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
		!equalToken(r.Header.Get("X-CSRF-Token"), session.CSRFToken) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_token_mismatch"})
		return false
	}
	*r = *r.WithContext(context.WithValue(r.Context(), ticketAdminIdentityKey{}, user))
	return true
}

func authenticatedAdminUser(r *http.Request) repository.AuthenticatedUser {
	user, _ := r.Context().Value(ticketAdminIdentityKey{}).(repository.AuthenticatedUser)
	return user
}

func applyAdminMasterActor(r *http.Request, input *repository.AdminMasterDataInput) {
	user := authenticatedAdminUser(r)
	if user.ID == 0 {
		return
	}
	input.ActorID = user.ID
	input.ActorName = user.Name
	input.IPAddress = clientAddress(r.RemoteAddr)
	input.UserAgent = r.UserAgent()
}

func userHasAnyRole(user repository.AuthenticatedUser, roles ...string) bool {
	for _, current := range user.Roles {
		for _, required := range roles {
			if current == required {
				return true
			}
		}
	}
	return false
}

func userHasPermission(user repository.AuthenticatedUser, permission string) bool {
	for _, current := range user.Permissions {
		if current == permission {
			return true
		}
	}
	return false
}

func applyTicketAdminActor(
	r *http.Request,
	actorID *int64,
	actorName, actorType, ipAddress, userAgent *string,
) {
	user, ok := r.Context().Value(ticketAdminIdentityKey{}).(repository.AuthenticatedUser)
	if !ok {
		return
	}

	*actorID = user.ID
	*actorName = user.Name
	*actorType = "IT Staff"
	if userHasAnyRole(user, "Superadmin") {
		*actorType = "Superadmin"
	}
	*ipAddress = clientAddress(r.RemoteAddr)
	*userAgent = r.UserAgent()
}

func (h *Handler) enforcePublicRateLimit(w http.ResponseWriter, r *http.Request, limiter *loginLimiter, limit int) bool {
	if limiter == nil || limiter.now == nil {
		return true
	}
	key := publicClientKey(r)
	if !limiter.allowWithLimit(key, limit) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_attempts"})
		return false
	}
	limiter.fail(key)
	return true
}

func publicClientKey(r *http.Request) string {
	remoteIP := clientAddress(r.RemoteAddr)
	if parsed := net.ParseIP(remoteIP); parsed != nil && parsed.IsLoopback() {
		forwarded := strings.TrimSpace(r.Header.Get("X-Helpdesk-Client-IP"))
		if net.ParseIP(forwarded) != nil {
			return forwarded
		}
	}
	return remoteIP
}

func (h *Handler) searchPublicTickets(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicReadLimit, 20) {
		return
	}
	reporterName := strings.TrimSpace(r.URL.Query().Get("reporter_name"))
	if reporterName == "" || len([]rune(reporterName)) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_reporter_name"})
		return
	}

	page := 1
	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil || parsedPage < 1 || parsedPage > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_page"})
			return
		}
		page = parsedPage
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	results, err := h.tickets.SearchPublicTickets(r.Context(), reporterName, page, 10)
	if err != nil {
		slog.Error("search public tickets", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data":  results.Data,
		"links": ticketSearchLinks(reporterName, results.Page, results.LastPage),
		"total": results.Total,
		"from":  results.From,
		"to":    results.To,
	})
}

func ticketSearchLinks(reporterName string, page, lastPage int) []map[string]any {
	link := func(label string, targetPage int, active bool) map[string]any {
		query := url.Values{
			"search_type": {"reporter_name"},
			"search_term": {reporterName},
		}
		if targetPage > 1 {
			query.Set("page", strconv.Itoa(targetPage))
		}
		return map[string]any{
			"url":    "/cek-status?" + query.Encode(),
			"label":  label,
			"active": active,
		}
	}

	var previousURL any
	if page > 1 {
		previousURL = link("Previous", page-1, false)["url"]
	}
	links := []map[string]any{{"url": previousURL, "label": "Previous", "active": false}}
	if lastPage <= 5 {
		for current := 1; current <= lastPage; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
	} else {
		start := max(1, page-2)
		end := min(lastPage, page+2)
		for current := start; current <= end; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
	}
	var nextURL any
	if page < lastPage {
		nextURL = link("Next", page+1, false)["url"]
	}
	links = append(links, map[string]any{"url": nextURL, "label": "Next", "active": false})
	return links
}

func (h *Handler) getActiveCategories(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicReadLimit, 60) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	categories, err := h.tickets.GetActiveCategories(r.Context())
	if err != nil {
		slog.Error("get active categories", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": categories})
}

func (h *Handler) getAppearanceColors(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicReadLimit, 60) {
		return
	}
	store, ok := h.tickets.(appearanceColorStore)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	colors, err := store.GetAppearanceColors(r.Context())
	if err != nil {
		slog.Error("get appearance colors", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, colors)
}

func (h *Handler) createGuestTicket(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicCreateLimit, 10) {
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input repository.CreateGuestTicketInput
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validationErrors := repository.ValidateGuestTicket(&input); len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validationErrors})
		return
	}

	receipt, err := h.tickets.CreateGuestTicket(r.Context(), input)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryUnavailable) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"category_id": "Kategori yang dipilih tidak valid atau sudah tidak aktif."},
			})
			return
		}
		if errors.Is(err, repository.ErrNoTicketStatus) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ticket_status_unavailable"})
			return
		}
		slog.Error("create guest ticket", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	h.publishTicketEvent(r.Context(), broadcast.Event{
		Name:    "NewTicketNotification",
		UserIDs: receipt.NotifiableUserIDs,
		Payload: map[string]any{
			"ticket_id":     receipt.ID,
			"ticket_number": receipt.TicketNumber,
			"title":         receipt.Title,
			"reporter_name": receipt.ReporterName,
			"unread_count":  receipt.UnreadCount,
			"action":        "new_ticket",
		},
	})
	writeJSON(w, http.StatusCreated, receipt)
}

func (h *Handler) getPublicTicket(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicReadLimit, 20) {
		return
	}
	ticketNumber := strings.ToUpper(strings.TrimSpace(r.PathValue("ticketNumber")))
	if len(ticketNumber) > 25 || !ticketNumberPattern.MatchString(ticketNumber) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_number"})
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	ticket, err := h.tickets.GetPublicTicket(r.Context(), ticketNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
			return
		}
		slog.Error("get public ticket", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	writeJSON(w, http.StatusOK, ticket)
}

func (h *Handler) getTicketSuccessReceipt(w http.ResponseWriter, r *http.Request) {
	if !h.enforcePublicRateLimit(w, r, &h.publicReadLimit, 20) {
		return
	}
	ticketNumber := strings.ToUpper(strings.TrimSpace(r.PathValue("ticketNumber")))
	if len(ticketNumber) > 25 || !ticketNumberPattern.MatchString(ticketNumber) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_ticket_number"})
		return
	}
	if h.tickets == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	receipt, err := h.tickets.GetTicketSuccessReceipt(r.Context(), ticketNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket_not_found"})
			return
		}
		slog.Error("get ticket success receipt", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write JSON response", "error", err)
	}
}
