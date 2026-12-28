package http

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPwnedPasswordCheckerUsesKAnonymityPrefixAndPadding(t *testing.T) {
	password := "example-password-for-test"
	hash := sha1.Sum([]byte(password))
	encoded := strings.ToUpper(hex.EncodeToString(hash[:]))
	prefix, suffix := encoded[:5], encoded[5:]
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+prefix {
			t.Errorf("request path = %q; want only SHA-1 prefix", r.URL.Path)
		}
		if r.Header.Get("Add-Padding") != "true" {
			t.Errorf("Add-Padding = %q, want true", r.Header.Get("Add-Padding"))
		}
		if strings.Contains(r.URL.String(), password) {
			t.Error("request URL contains the password")
		}
		_, _ = w.Write([]byte(suffix + ":4\r\n"))
	}))
	defer server.Close()

	checker := pwnedPasswordChecker{client: server.Client(), endpoint: server.URL + "/"}
	compromised, err := checker.IsCompromised(context.Background(), password)
	if err != nil {
		t.Fatalf("IsCompromised() error = %v", err)
	}
	if !compromised {
		t.Fatal("IsCompromised() = false, want true")
	}
}

func TestPwnedPasswordCheckerReportsUnavailableService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	checker := pwnedPasswordChecker{client: server.Client(), endpoint: server.URL + "/"}
	if _, err := checker.IsCompromised(context.Background(), "password"); err == nil {
		t.Fatal("IsCompromised() error = nil, want service error")
	}
}
