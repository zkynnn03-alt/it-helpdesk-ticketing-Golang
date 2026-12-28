package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	UserID    int64
	CSRFToken string
	ExpiresAt time.Time
}

type sessionRecord struct {
	UserID    int64     `json:"user_id"`
	CSRFToken string    `json:"csrf_token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type FileStore struct {
	dir      string
	lifetime time.Duration
	now      func() time.Time
}

func NewFileStore(dir string, lifetime time.Duration) (*FileStore, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, fmt.Errorf("session directory must be set")
	}
	if lifetime <= 0 {
		return nil, fmt.Errorf("session lifetime must be greater than zero")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create session directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, fmt.Errorf("secure session directory: %w", err)
	}

	return &FileStore{
		dir:      dir,
		lifetime: lifetime,
		now:      time.Now,
	}, nil
}

func (s *FileStore) Create(userID int64) (string, Session, error) {
	if s == nil || userID < 1 {
		return "", Session{}, fmt.Errorf("valid user ID is required")
	}
	return s.CreateWithLifetime(userID, s.lifetime)
}

func (s *FileStore) CreateWithLifetime(userID int64, lifetime time.Duration) (string, Session, error) {
	if s == nil || userID < 1 {
		return "", Session{}, fmt.Errorf("valid user ID is required")
	}
	if lifetime <= 0 {
		return "", Session{}, fmt.Errorf("session lifetime must be greater than zero")
	}
	token, err := randomToken()
	if err != nil {
		return "", Session{}, fmt.Errorf("generate session token: %w", err)
	}
	csrfToken, err := randomToken()
	if err != nil {
		return "", Session{}, fmt.Errorf("generate CSRF token: %w", err)
	}

	now := s.now().UTC()
	session := Session{
		UserID:    userID,
		CSRFToken: csrfToken,
		ExpiresAt: now.Add(lifetime),
	}
	record := sessionRecord{
		UserID:    session.UserID,
		CSRFToken: session.CSRFToken,
		ExpiresAt: session.ExpiresAt,
	}
	if err := s.write(token, record); err != nil {
		return "", Session{}, err
	}
	return token, session, nil
}

func (s *FileStore) Get(token string) (Session, error) {
	if s == nil {
		return Session{}, ErrSessionNotFound
	}
	if _, err := decodeToken(token); err != nil {
		return Session{}, ErrSessionNotFound
	}

	data, err := os.ReadFile(s.path(token))
	if errors.Is(err, os.ErrNotExist) {
		return Session{}, ErrSessionNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("read session: %w", err)
	}

	var record sessionRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return Session{}, fmt.Errorf("decode session: %w", err)
	}
	if record.UserID < 1 || record.CSRFToken == "" {
		return Session{}, fmt.Errorf("invalid stored session")
	}
	if !record.ExpiresAt.After(s.now()) {
		if err := os.Remove(s.path(token)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Session{}, fmt.Errorf("remove expired session: %w", err)
		}
		return Session{}, ErrSessionNotFound
	}

	return Session{
		UserID:    record.UserID,
		CSRFToken: record.CSRFToken,
		ExpiresAt: record.ExpiresAt,
	}, nil
}

func (s *FileStore) Delete(token string) error {
	if s == nil {
		return nil
	}
	if _, err := decodeToken(token); err != nil {
		return nil
	}
	if err := os.Remove(s.path(token)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *FileStore) write(token string, record sessionRecord) error {
	file, err := os.CreateTemp(s.dir, ".session-*")
	if err != nil {
		return fmt.Errorf("create temporary session file: %w", err)
	}
	tempPath := file.Name()
	defer func() {
		_ = os.Remove(tempPath)
	}()

	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("secure session file: %w", err)
	}
	if err := json.NewEncoder(file).Encode(record); err != nil {
		_ = file.Close()
		return fmt.Errorf("write session file: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync session file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close session file: %w", err)
	}
	if err := os.Rename(tempPath, s.path(token)); err != nil {
		return fmt.Errorf("publish session file: %w", err)
	}
	return nil
}

func (s *FileStore) path(token string) string {
	sum := sha256.Sum256([]byte(token))
	return filepath.Join(s.dir, hex.EncodeToString(sum[:])+".json")
}

func randomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func decodeToken(token string) ([]byte, error) {
	if len(token) != 43 || strings.ContainsAny(token, `/\`) {
		return nil, fmt.Errorf("invalid token")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return nil, fmt.Errorf("invalid token")
	}
	return decoded, nil
}
