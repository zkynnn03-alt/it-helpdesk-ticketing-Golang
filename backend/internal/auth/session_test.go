package auth

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileStoreCreatesAndLoadsSession(t *testing.T) {
	now := time.Date(2026, 11, 23, 3, 0, 0, 0, time.UTC)
	store := newTestFileStore(t, time.Hour)
	store.now = func() time.Time { return now }

	token, created, err := store.Create(42)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(token) != 43 {
		t.Fatalf("token length = %d, want 43", len(token))
	}
	if created.UserID != 42 || created.CSRFToken == "" || !created.ExpiresAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("created session has unexpected values: %#v", created)
	}

	got, err := store.Get(token)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != created {
		t.Fatalf("Get() = %#v, want %#v", got, created)
	}

	entries, err := os.ReadDir(store.dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("stored files = %d, want 1", len(entries))
	}
	if strings.Contains(entries[0].Name(), token) {
		t.Fatal("session token must not appear in the stored filename")
	}
}

func TestFileStoreRejectsExpiredAndMalformedSessions(t *testing.T) {
	now := time.Date(2026, 11, 23, 3, 0, 0, 0, time.UTC)
	store := newTestFileStore(t, time.Minute)
	store.now = func() time.Time { return now }

	token, _, err := store.Create(7)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	store.now = func() time.Time { return now.Add(time.Minute) }
	if _, err := store.Get(token); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get(expired token) error = %v, want ErrSessionNotFound", err)
	}
	if _, err := os.Stat(store.path(token)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expired session file still exists; stat error = %v", err)
	}

	if _, err := store.Get("../session"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get(malformed token) error = %v, want ErrSessionNotFound", err)
	}
}

func TestFileStoreDeletesSession(t *testing.T) {
	store := newTestFileStore(t, time.Hour)
	token, _, err := store.Create(11)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := store.Delete(token); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := store.Get(token); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get(deleted token) error = %v, want ErrSessionNotFound", err)
	}
	if err := store.Delete(token); err != nil {
		t.Fatalf("Delete() should be idempotent, got %v", err)
	}
}

func TestNewFileStoreValidatesConfiguration(t *testing.T) {
	if _, err := NewFileStore("", time.Hour); err == nil {
		t.Fatal("NewFileStore() accepted an empty directory")
	}
	if _, err := NewFileStore(filepath.Join(t.TempDir(), "sessions"), 0); err == nil {
		t.Fatal("NewFileStore() accepted a non-positive lifetime")
	}
}

func newTestFileStore(t *testing.T, lifetime time.Duration) *FileStore {
	t.Helper()
	store, err := NewFileStore(filepath.Join(t.TempDir(), "sessions"), lifetime)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}
	return store
}
