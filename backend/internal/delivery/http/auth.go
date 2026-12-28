package http

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	sessionauth "it-helpdesk-ticketing-golang/backend/internal/auth"
	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

const sessionCookieName = "helpdesk_session"

type AuthStore interface {
	Authenticate(context.Context, string, string) (repository.AuthenticatedUser, error)
	GetUser(context.Context, int64) (repository.AuthenticatedUser, error)
}

type SessionStore interface {
	CreateWithLifetime(int64, time.Duration) (string, sessionauth.Session, error)
	Get(string) (sessionauth.Session, error)
	Delete(string) error
}

type AuthConfig struct {
	CookieSecure            bool
	SessionLifetime         time.Duration
	RememberSessionLifetime time.Duration
	PasswordMinimumLength   int
	RequireComplexPassword  bool
	CheckUncompromisedPassword bool
	PasswordResetURL        string
}

type authHandler struct {
	users                AuthStore
	sessions             SessionStore
	config               AuthConfig
	passwordChecker      passwordCompromisedChecker
	limiter              loginLimiter
	passwordRequestLimit loginLimiter
	passwordResetLimit   loginLimiter
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

type authResponse struct {
	User      repository.AuthenticatedUser `json:"user"`
	CSRFToken string                       `json:"csrf_token"`
	ExpiresAt time.Time                    `json:"expires_at"`
}

type loginAttempt struct {
	count   int
	expires time.Time
}

type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string]loginAttempt
	now      func() time.Time
}

func newAuthHandler(users AuthStore, sessions SessionStore, config AuthConfig) *authHandler {
	return &authHandler{
		users:    users,
		sessions: sessions,
		config:   config,
		passwordChecker: newPwnedPasswordChecker(),
		limiter: loginLimiter{
			attempts: make(map[string]loginAttempt),
			now:      time.Now,
		},
		passwordRequestLimit: loginLimiter{
			attempts: make(map[string]loginAttempt),
			now:      time.Now,
		},
		passwordResetLimit: loginLimiter{
			attempts: make(map[string]loginAttempt),
			now:      time.Now,
		},
	}
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	if err := decodeLoginRequest(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	if input.Email == "" || input.Password == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"email": "Email dan password wajib diisi."},
		})
		return
	}

	limiterKey := clientAddress(r.RemoteAddr)
	if !h.limiter.allow(limiterKey) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_attempts"})
		return
	}

	user, err := h.users.Authenticate(r.Context(), input.Email, input.Password)
	if errors.Is(err, repository.ErrInvalidCredentials) {
		h.limiter.fail(limiterKey)
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"password": "Password yang dimasukkan salah."},
		})
		return
	}
	if err != nil {
		slog.Error("authenticate user", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	h.limiter.clear(limiterKey)

	lifetime := h.config.SessionLifetime
	if input.Remember {
		lifetime = h.config.RememberSessionLifetime
	}
	token, session, err := h.sessions.CreateWithLifetime(user.ID, lifetime)
	if err != nil {
		slog.Error("create authentication session", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	if previous, err := r.Cookie(sessionCookieName); err == nil {
		if err := h.sessions.Delete(previous.Value); err != nil {
			slog.Error("revoke previous authentication session", "error", err)
			_ = h.sessions.Delete(token)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
			return
		}
	}
	h.setSessionCookie(w, token, lifetime)
	writeJSON(w, http.StatusOK, authResponse{
		User:      user,
		CSRFToken: session.CSRFToken,
		ExpiresAt: session.ExpiresAt,
	})
}

func (h *authHandler) currentSession(w http.ResponseWriter, r *http.Request) {
	user, session, ok := h.authenticatedUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, authResponse{
		User:      user,
		CSRFToken: session.CSRFToken,
		ExpiresAt: session.ExpiresAt,
	})
}

func (h *authHandler) authenticatedUser(w http.ResponseWriter, r *http.Request) (repository.AuthenticatedUser, sessionauth.Session, bool) {
	session, ok := h.sessionFromRequest(w, r)
	if !ok {
		return repository.AuthenticatedUser{}, sessionauth.Session{}, false
	}

	user, err := h.users.GetUser(r.Context(), session.UserID)
	if errors.Is(err, repository.ErrInvalidCredentials) {
		if deleteErr := h.sessions.Delete(sessionToken(r)); deleteErr != nil {
			slog.Error("revoke session for deleted user", "error", deleteErr)
		}
		h.clearSessionCookie(w)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return repository.AuthenticatedUser{}, sessionauth.Session{}, false
	}
	if err != nil {
		slog.Error("load authenticated user", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return repository.AuthenticatedUser{}, sessionauth.Session{}, false
	}
	return user, session, true
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		h.clearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	session, err := h.sessions.Get(cookie.Value)
	if errors.Is(err, sessionauth.ErrSessionNotFound) {
		h.clearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		slog.Error("load authentication session for logout", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	if r.Header.Get("X-CSRF-Token") == "" ||
		!equalToken(r.Header.Get("X-CSRF-Token"), session.CSRFToken) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_token_mismatch"})
		return
	}

	if err := h.sessions.Delete(sessionToken(r)); err != nil {
		slog.Error("delete authentication session", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return
	}
	h.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandler) sessionFromRequest(w http.ResponseWriter, r *http.Request) (sessionauth.Session, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return sessionauth.Session{}, false
	}
	session, err := h.sessions.Get(cookie.Value)
	if errors.Is(err, sessionauth.ErrSessionNotFound) {
		h.clearSessionCookie(w)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return sessionauth.Session{}, false
	}
	if err != nil {
		slog.Error("load authentication session", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
		return sessionauth.Session{}, false
	}
	return session, true
}

func (h *authHandler) setSessionCookie(w http.ResponseWriter, token string, lifetime time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(lifetime.Seconds()),
		HttpOnly: true,
		Secure:   h.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *authHandler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func decodeLoginRequest(w http.ResponseWriter, r *http.Request, input *loginRequest) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
	switch contentType {
	case "application/json":
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(input); err != nil {
			return err
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			return fmt.Errorf("unexpected login request data")
		}
		return nil
	case "application/x-www-form-urlencoded", "multipart/form-data", "":
		if err := r.ParseForm(); err != nil {
			return err
		}
		input.Email = r.PostForm.Get("email")
		input.Password = r.PostForm.Get("password")
		remember := r.PostForm.Get("remember")
		input.Remember = remember == "1" || strings.EqualFold(remember, "true") || strings.EqualFold(remember, "on")
		return nil
	default:
		return fmt.Errorf("unsupported login content type")
	}
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func clientAddress(remoteAddress string) string {
	host, _, err := net.SplitHostPort(remoteAddress)
	if err == nil {
		return host
	}
	return remoteAddress
}

func equalToken(left, right string) bool {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func (l *loginLimiter) allow(key string) bool {
	return l.allowWithLimit(key, 5)
}

func (l *loginLimiter) allowWithLimit(key string, limit int) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.attempts) >= 4096 {
		for currentKey, attempt := range l.attempts {
			if !now.Before(attempt.expires) {
				delete(l.attempts, currentKey)
			}
		}
	}
	attempt, exists := l.attempts[key]
	if !exists {
		return len(l.attempts) < 4096
	}
	if !now.Before(attempt.expires) {
		delete(l.attempts, key)
		return true
	}
	return attempt.count < limit
}

func (l *loginLimiter) fail(key string) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for currentKey, attempt := range l.attempts {
		if !now.Before(attempt.expires) {
			delete(l.attempts, currentKey)
		}
	}
	if attempt, exists := l.attempts[key]; exists && now.Before(attempt.expires) {
		attempt.count++
		l.attempts[key] = attempt
		return
	}
	if len(l.attempts) < 4096 {
		l.attempts[key] = loginAttempt{count: 1, expires: now.Add(time.Minute)}
	}
}

func (l *loginLimiter) clear(key string) {
	l.mu.Lock()
	delete(l.attempts, key)
	l.mu.Unlock()
}
