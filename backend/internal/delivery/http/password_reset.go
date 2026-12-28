package http

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"net/url"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

const (
	passwordResetTokenExpiry   = time.Hour
	passwordResetTokenThrottle = time.Minute
)

type passwordResetStore interface {
	CreatePasswordResetToken(context.Context, string, time.Time, time.Duration) (string, error)
	ResetPassword(context.Context, string, string, string, time.Time, time.Duration) error
}

type PasswordResetMailer interface {
	SendPasswordReset(context.Context, string, string) error
}

type passwordResetLinkRequest struct {
	Email string `json:"email"`
}

type passwordResetRequest struct {
	Email                string `json:"email"`
	Token                string `json:"token"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (h *Handler) requestPasswordResetLink(w http.ResponseWriter, r *http.Request) {
	if !h.authorizePasswordResetRequest(w, r) {
		return
	}
	var input passwordResetLinkRequest
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	input.Email = strings.TrimSpace(input.Email)
	if !validPasswordResetEmail(input.Email) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"email": "Masukkan alamat email yang valid."},
		})
		return
	}

	clientKey := passwordResetClientKey(r)
	if !h.auth.passwordRequestLimit.allow(clientKey) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_attempts"})
		return
	}
	h.auth.passwordRequestLimit.fail(clientKey)

	store, ok := h.passwordResetStore(w)
	if !ok {
		return
	}
	token, err := store.CreatePasswordResetToken(
		r.Context(), input.Email, time.Now().UTC(), passwordResetTokenThrottle,
	)
	if err != nil {
		slog.Error("create password reset link", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}

	if token != "" {
		if h.passwordResetMail == nil {
			slog.Error("send password reset email", "error", "mail transport is not configured")
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "mail_service_unavailable"})
			return
		}
		link, err := h.passwordResetLink(input.Email, token)
		if err != nil {
			slog.Error("build password reset link", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
			return
		}
		if err := h.passwordResetMail.SendPasswordReset(r.Context(), input.Email, link); err != nil {
			slog.Error("send password reset email", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "mail_service_unavailable"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (h *Handler) passwordResetLink(email, token string) (string, error) {
	baseURL := strings.TrimSpace(h.auth.config.PasswordResetURL)
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("password reset base URL must be an absolute HTTP(S) URL")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/reset-password/" + url.PathEscape(token)
	query := parsed.Query()
	query.Set("email", email)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !h.authorizePasswordResetRequest(w, r) {
		return
	}
	var input passwordResetRequest
	if !decodeInternalJSON(w, r, &input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if validation := validatePasswordReset(input, h.auth.config); len(validation) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": validation})
		return
	}
	if h.auth.config.CheckUncompromisedPassword {
		compromised, err := h.auth.passwordChecker.IsCompromised(r.Context(), input.Password)
		if err != nil {
			slog.Error("check password against breach corpus", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "password_policy_unavailable"})
			return
		}
		if compromised {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"errors": map[string]string{"password": "Password ini pernah ditemukan dalam kebocoran data. Gunakan password lain."},
			})
			return
		}
	}

	clientKey := passwordResetClientKey(r)
	if !h.auth.passwordResetLimit.allow(clientKey) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"email": "Tautan reset password tidak valid atau sudah kedaluwarsa."},
		})
		return
	}
	h.auth.passwordResetLimit.fail(clientKey)

	store, ok := h.passwordResetStore(w)
	if !ok {
		return
	}
	err := store.ResetPassword(
		r.Context(),
		input.Email,
		input.Token,
		input.Password,
		time.Now().UTC(),
		passwordResetTokenExpiry,
	)
	if errors.Is(err, repository.ErrInvalidPasswordResetToken) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"email": "Tautan reset password tidak valid atau sudah kedaluwarsa."},
		})
		return
	}
	if err != nil {
		slog.Error("reset account password", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (h *Handler) authorizePasswordResetRequest(w http.ResponseWriter, r *http.Request) bool {
	if !h.authorizeInternal(w, r) {
		return false
	}
	if h.auth == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "authentication_not_configured"})
		return false
	}
	return true
}

func (h *Handler) passwordResetStore(w http.ResponseWriter) (passwordResetStore, bool) {
	if h.auth == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "authentication_not_configured"})
		return nil, false
	}
	store, ok := h.auth.users.(passwordResetStore)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return nil, false
	}
	return store, true
}

func validPasswordResetEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value && strings.Contains(value, "@")
}

func validatePasswordReset(input passwordResetRequest, config AuthConfig) map[string]string {
	validation := make(map[string]string)
	if !validPasswordResetEmail(strings.TrimSpace(input.Email)) {
		validation["email"] = "Masukkan alamat email yang valid."
	}
	if strings.TrimSpace(input.Token) == "" {
		validation["token"] = "Tautan reset password tidak valid atau sudah kedaluwarsa."
	}
	if input.Password == "" {
		validation["password"] = "Password wajib diisi."
	} else {
		minimum := config.PasswordMinimumLength
		if minimum < 1 {
			minimum = 8
		}
		length := utf8.RuneCountInString(input.Password)
		if length < minimum {
			validation["password"] = "Password minimal " + strconv.Itoa(minimum) + " karakter."
		} else if length > 100 {
			validation["password"] = "Password tidak boleh lebih dari 100 karakter."
		} else if len(input.Password) > 72 {
			validation["password"] = "Password terlalu panjang."
		} else if config.RequireComplexPassword && !hasComplexPassword(input.Password) {
			validation["password"] = "Password harus memiliki huruf besar, huruf kecil, angka, dan simbol."
		}
	}
	if input.Password != input.PasswordConfirmation {
		validation["password_confirmation"] = "Konfirmasi password tidak cocok."
	}
	return validation
}

func hasComplexPassword(password string) bool {
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, character := range password {
		switch {
		case 'A' <= character && character <= 'Z':
			hasUpper = true
		case 'a' <= character && character <= 'z':
			hasLower = true
		case '0' <= character && character <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSymbol
}

func passwordResetClientKey(r *http.Request) string {
	clientIP := strings.TrimSpace(r.Header.Get("X-Helpdesk-Client-IP"))
	if net.ParseIP(clientIP) == nil {
		clientIP = clientAddress(r.RemoteAddr)
	}
	return clientIP
}
