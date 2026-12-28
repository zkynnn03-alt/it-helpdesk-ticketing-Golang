package http

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	var content bytes.Buffer
	if err := png.Encode(&content, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

func newTestProofStorage(t *testing.T) ProofStorage {
	t.Helper()
	storage, err := NewLocalProofStorage(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	return storage
}

func TestLocalProofStorageStoresAndOpensValidatedImage(t *testing.T) {
	storage := newTestProofStorage(t)
	content := testPNG(t)

	proof, err := storage.Store(42, "proof.png", content)
	if err != nil {
		t.Fatalf("Store() error = %v", err)
	}
	if proof.Disk != "local" || proof.MIMEType != "image/png" || proof.SizeBytes != int64(len(content)) {
		t.Fatalf("unexpected proof metadata: %#v", proof)
	}
	if !strings.HasPrefix(proof.Path, "ticket-proofs/42/") {
		t.Fatalf("proof path = %q", proof.Path)
	}

	file, err := storage.Open(proof)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer file.Close()
	stored, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read stored proof: %v", err)
	}
	if !bytes.Equal(stored, content) {
		t.Fatal("stored proof content does not match uploaded content")
	}
}

func TestLocalProofStorageRejectsInvalidImageAndPath(t *testing.T) {
	storage := newTestProofStorage(t)
	if _, err := storage.Store(42, "proof.png", []byte("not an image")); !errors.Is(err, errInvalidProofImage) {
		t.Fatalf("Store() error = %v, want invalid image", err)
	}
	if _, err := storage.Open(repository.ResolutionProof{Disk: "local", Path: "ticket-proofs/../private.png"}); err == nil {
		t.Fatal("Open() accepted a traversal path")
	}
}

func TestResolveAdminTicketAcceptsMultipartProofAndCleansUpOnFailure(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		resolveErr   error
		wantStatus   int
		wantRetained bool
	}{
		{name: "committed proof", wantStatus: http.StatusOK, wantRetained: true},
		{name: "rejected resolution", resolveErr: repository.ErrAdminTicketDenied, wantStatus: http.StatusConflict},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			storage := newTestProofStorage(t)
			var received repository.ResolveAdminTicketInput
			store := ticketStoreStub{
				resolve: func(_ context.Context, ticketID int64, input repository.ResolveAdminTicketInput) (repository.AdminTicketUpdateResult, error) {
					if ticketID != 42 {
						t.Fatalf("ticket ID = %d, want 42", ticketID)
					}
					received = input
					return repository.AdminTicketUpdateResult{TicketNumber: "TKT-20261117-0001"}, testCase.resolveErr
				},
			}
			body, contentType := multipartResolutionBody(t, testPNG(t))
			request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/42/resolve", body)
			request.Header.Set("Content-Type", contentType)
			request.Header.Set("Authorization", "Bearer test-key")
			response := httptest.NewRecorder()

			newRouter(store, "test-key", nil, storage, nil).ServeHTTP(response, request)

			if response.Code != testCase.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, testCase.wantStatus, response.Body.String())
			}
			if received.Proof == nil || received.Proof.MIMEType != "image/png" || received.Proof.OriginalName != "proof.png" {
				t.Fatalf("resolution input proof = %#v", received.Proof)
			}
			fullPath := filepath.Join(storage.(*localProofStorage).root, filepath.FromSlash(received.Proof.Path))
			_, err := os.Stat(fullPath)
			if testCase.wantRetained && err != nil {
				t.Fatalf("committed proof missing: %v", err)
			}
			if !testCase.wantRetained && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("uncommitted proof still exists (stat error = %v)", err)
			}
		})
	}
}

func multipartResolutionBody(t *testing.T, proof []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	fields := map[string]string{
		"actor_id":         "7",
		"actor_name":       "Andi",
		"actor_type":       "IT Staff",
		"lock_minutes":     "30",
		"resolution_notes": "Koneksi pulih.",
		"note":             "Kabel diganti.",
	}
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("proof_photo", "proof.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(proof); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return body, writer.FormDataContentType()
}

func TestGetAdminTicketProofFileRequiresInternalAuthorization(t *testing.T) {
	storage := newTestProofStorage(t)
	fileBytes := testPNG(t)
	proof, err := storage.Store(42, "proof.png", fileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := ticketStoreStub{
		adminProofFile: func(_ context.Context, ticketID, attachmentID int64) (repository.AdminTicketProofFile, error) {
			if ticketID != 42 || attachmentID != 9 {
				t.Fatalf("proof lookup IDs = (%d, %d)", ticketID, attachmentID)
			}
			return repository.AdminTicketProofFile{
				Disk: proof.Disk, Path: proof.Path, OriginalName: proof.OriginalName, MIMEType: proof.MIMEType,
			}, nil
		},
	}
	handler := newRouter(store, "test-key", nil, storage, nil)

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets/42/attachments/9", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tickets/42/attachments/9", nil)
	request.Header.Set("Authorization", "Bearer test-key")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), fileBytes) {
		t.Fatalf("response status/body = %d/%d bytes", response.Code, response.Body.Len())
	}
	if response.Header().Get("Content-Type") != "image/png" ||
		response.Header().Get("X-Content-Type-Options") != "nosniff" ||
		response.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("unsafe proof response headers: %#v", response.Header())
	}
}
