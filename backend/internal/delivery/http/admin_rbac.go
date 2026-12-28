package http

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	nethttp "net/http"
	"net/url"
	"strconv"
	"strings"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

func (h *Handler) listAdminRBACUsers(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	page, valid := adminRBACPage(r)
	if !valid {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_page"})
		return
	}
	result, err := store.ListAdminRBACUsers(r.Context(), r.URL.Query().Get("keyword"), r.URL.Query().Get("role"), page, 15)
	if err != nil {
		slog.Error("list admin users", "error", err)
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, nethttp.StatusOK, adminRBACPageResponse(
		result.Data, result.Total, result.From, result.To, result.Page, result.LastPage,
		"/admin/users", r.URL.Query(),
	))
}

func (h *Handler) listAdminRBACRoles(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	roles, err := store.ListAdminRBACRoles(r.Context())
	if err != nil {
		slog.Error("list admin roles", "error", err)
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"data": roles})
}

func (h *Handler) getAdminRBACUser(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	userID, ok := positivePathID(r.PathValue("userID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "user_not_found"})
		return
	}
	user, err := store.GetAdminRBACUser(r.Context(), userID)
	if err != nil {
		writeAdminRBACError(w, err, "load admin user")
		return
	}
	writeJSON(w, nethttp.StatusOK, user)
}

func (h *Handler) createAdminRBACUser(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	var input repository.AdminRBACUserInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validation := repository.ValidateAdminRBACUser(input, false); len(validation) > 0 {
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{"errors": validation})
		return
	}
	user, err := store.CreateAdminRBACUser(r.Context(), input, adminRBACActor(r))
	if err != nil {
		writeAdminRBACMutationError(w, err, "email")
		return
	}
	writeJSON(w, nethttp.StatusCreated, user)
}

func (h *Handler) updateAdminRBACUser(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	userID, ok := positivePathID(r.PathValue("userID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "user_not_found"})
		return
	}
	var input repository.AdminRBACUserInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validation := repository.ValidateAdminRBACUser(input, true); len(validation) > 0 {
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{"errors": validation})
		return
	}
	user, err := store.UpdateAdminRBACUser(r.Context(), userID, input, adminRBACActor(r))
	if err != nil {
		writeAdminRBACMutationError(w, err, "email")
		return
	}
	writeJSON(w, nethttp.StatusOK, user)
}

func (h *Handler) deleteAdminRBACUser(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	userID, ok := positivePathID(r.PathValue("userID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "user_not_found"})
		return
	}
	name, err := store.DeleteAdminRBACUser(r.Context(), userID, adminRBACActor(r))
	if err != nil {
		if errors.Is(err, repository.ErrAdminRBACProtected) {
			writeJSON(w, nethttp.StatusConflict, map[string]string{"error": "protected_user"})
			return
		}
		writeAdminRBACError(w, err, "delete admin user")
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"deleted": true, "name": name})
}

func (h *Handler) listAdminRBACRolesPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	page, valid := adminRBACPage(r)
	if !valid {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_page"})
		return
	}
	result, err := store.ListAdminRBACRolePage(r.Context(), r.URL.Query().Get("keyword"), page, 15)
	if err != nil {
		slog.Error("list admin roles page", "error", err)
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, nethttp.StatusOK, adminRBACPageResponse(
		result.Data, result.Total, result.From, result.To, result.Page, result.LastPage,
		"/admin/roles", r.URL.Query(),
	))
}

func (h *Handler) listAdminRBACPermissions(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	permissions, err := store.ListAdminRBACPermissions(r.Context())
	if err != nil {
		slog.Error("list admin role permissions", "error", err)
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"data": permissions})
}

func (h *Handler) getAdminRBACRole(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	roleID, ok := positivePathID(r.PathValue("roleID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "role_not_found"})
		return
	}
	role, err := store.GetAdminRBACRole(r.Context(), roleID)
	if err != nil {
		writeAdminRBACError(w, err, "load admin role")
		return
	}
	writeJSON(w, nethttp.StatusOK, role)
}

func (h *Handler) createAdminRBACRole(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	var input repository.AdminRBACRoleInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validation := repository.ValidateAdminRBACRole(input); len(validation) > 0 {
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{"errors": validation})
		return
	}
	role, err := store.CreateAdminRBACRole(r.Context(), input, adminRBACActor(r))
	if err != nil {
		writeAdminRBACRoleMutationError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusCreated, role)
}

func (h *Handler) updateAdminRBACRole(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	roleID, ok := positivePathID(r.PathValue("roleID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "role_not_found"})
		return
	}
	var input repository.AdminRBACRoleInput
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validation := repository.ValidateAdminRBACRole(input); len(validation) > 0 {
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{"errors": validation})
		return
	}
	role, err := store.UpdateAdminRBACRole(r.Context(), roleID, input, adminRBACActor(r))
	if err != nil {
		writeAdminRBACRoleMutationError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, role)
}

func (h *Handler) deleteAdminRBACRole(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !h.authorizeInternal(w, r) {
		return
	}
	store, ok := h.adminRBACStore(w)
	if !ok {
		return
	}
	roleID, ok := positivePathID(r.PathValue("roleID"))
	if !ok {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "role_not_found"})
		return
	}
	name, err := store.DeleteAdminRBACRole(r.Context(), roleID, adminRBACActor(r))
	if err != nil {
		if errors.Is(err, repository.ErrAdminRBACProtected) {
			writeJSON(w, nethttp.StatusConflict, map[string]string{"error": "protected_role"})
			return
		}
		writeAdminRBACError(w, err, "delete admin role")
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"deleted": true, "name": name})
}

func (h *Handler) adminRBACStore(w nethttp.ResponseWriter) (adminRBACStore, bool) {
	store, ok := h.tickets.(adminRBACStore)
	if !ok {
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return nil, false
	}
	return store, true
}

func adminRBACActor(r *nethttp.Request) repository.AdminRBACActor {
	user := authenticatedAdminUser(r)
	ipAddress := strings.TrimSpace(r.Header.Get("X-Helpdesk-Client-IP"))
	if net.ParseIP(ipAddress) == nil {
		ipAddress = clientAddress(r.RemoteAddr)
	}
	userAgent := r.Header.Get("X-Helpdesk-Client-User-Agent")
	if len(userAgent) > 4096 {
		userAgent = ""
	}
	if userAgent == "" {
		userAgent = r.UserAgent()
	}
	return repository.AdminRBACActor{
		UserID: user.ID, Name: user.Name, IPAddress: ipAddress, UserAgent: userAgent,
	}
}

func adminRBACPage(r *nethttp.Request) (int, bool) {
	value := r.URL.Query().Get("page")
	if value == "" {
		return 1, true
	}
	page, err := strconv.Atoi(value)
	return page, err == nil && page > 0 && page <= 1_000_000
}

func positivePathID(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func adminRBACPageResponse[T any](
	data []T,
	total int64,
	from, to *int,
	page, lastPage int,
	path string,
	query url.Values,
) map[string]any {
	filteredQuery := url.Values{}
	for _, key := range []string{"keyword", "role"} {
		if value := query.Get(key); value != "" {
			filteredQuery.Set(key, value)
		}
	}
	link := func(label string, target int, active bool) map[string]any {
		values := url.Values{}
		for key, entries := range filteredQuery {
			values[key] = append([]string(nil), entries...)
		}
		if target > 1 {
			values.Set("page", strconv.Itoa(target))
		}
		var href any
		if target >= 1 && target <= lastPage {
			href = path
			if encoded := values.Encode(); encoded != "" {
				href = fmt.Sprintf("%s?%s", path, encoded)
			}
		}
		return map[string]any{"url": href, "label": label, "active": active}
	}
	links := []map[string]any{link("&laquo; Previous", page-1, false)}
	if lastPage <= 5 {
		for current := 1; current <= lastPage; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
	} else {
		start, end := max(1, page-2), min(lastPage, page+2)
		if start > 1 {
			links = append(links, link("1", 1, page == 1))
			if start > 2 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
		}
		for current := start; current <= end; current++ {
			links = append(links, link(strconv.Itoa(current), current, current == page))
		}
		if end < lastPage {
			if end < lastPage-1 {
				links = append(links, map[string]any{"url": nil, "label": "...", "active": false})
			}
			links = append(links, link(strconv.Itoa(lastPage), lastPage, page == lastPage))
		}
	}
	links = append(links, link("Next &raquo;", page+1, false))
	return map[string]any{
		"data": data, "links": links, "total": total, "from": from, "to": to,
		"current_page": page, "last_page": lastPage, "per_page": 15, "path": path,
	}
}

func writeAdminRBACError(w nethttp.ResponseWriter, err error, operation string) {
	if errors.Is(err, repository.ErrAdminRBACNotFound) {
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}
	slog.Error(operation, "error", err)
	writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
}

func writeAdminRBACMutationError(w nethttp.ResponseWriter, err error, uniqueField string) {
	switch {
	case errors.Is(err, repository.ErrAdminRBACNotFound):
		writeJSON(w, nethttp.StatusNotFound, map[string]string{"error": "not_found"})
	case errors.Is(err, repository.ErrAdminRBACProtected):
		writeJSON(w, nethttp.StatusConflict, map[string]string{"error": "protected"})
	case errors.Is(err, repository.ErrAdminRBACConflict):
		message := "Email sudah terdaftar."
		if uniqueField == "name" {
			message = "Role sudah terdaftar."
		}
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{uniqueField: message},
		})
	case errors.Is(err, repository.ErrAdminRBACValidation):
		field, message := "role", "Role tidak valid."
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{field: message},
		})
	default:
		slog.Error("mutate admin RBAC record", "error", err)
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
	}
}

func writeAdminRBACRoleMutationError(w nethttp.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrAdminRBACValidation) {
		writeJSON(w, nethttp.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"permissions": "Izin yang dipilih tidak valid."},
		})
		return
	}
	writeAdminRBACMutationError(w, err, "name")
}
