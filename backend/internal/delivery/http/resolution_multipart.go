package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

func (h *Handler) decodeAdminTicketResolution(
	w http.ResponseWriter,
	r *http.Request,
	ticketID int64,
) (repository.ResolveAdminTicketInput, *repository.ResolutionProof, bool) {
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_content_type"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	if mediaType != "multipart/form-data" {
		var input repository.ResolveAdminTicketInput
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return repository.ResolveAdminTicketInput{}, nil, false
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return repository.ResolveAdminTicketInput{}, nil, false
		}
		return input, nil, true
	}

	if h.proofs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ticket_proof_storage_not_configured"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request_too_large"})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_multipart_form"})
		}
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	if r.MultipartForm != nil {
		defer func() {
			if err := r.MultipartForm.RemoveAll(); err != nil {
				slog.Error("remove temporary ticket proof upload", "error", err)
			}
		}()
	}
	if len(r.MultipartForm.File["proof_photo"]) > 1 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"proof_photo": "Unggah satu bukti foto saja."},
		})
		return repository.ResolveAdminTicketInput{}, nil, false
	}

	actorID, ok := parseInt64Form(r.FormValue("actor_id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_form_data"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	lockMinutes, ok := parseIntForm(r.FormValue("lock_minutes"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_form_data"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	input := repository.ResolveAdminTicketInput{
		ActorID:     actorID,
		ActorName:   r.FormValue("actor_name"),
		ActorType:   r.FormValue("actor_type"),
		IPAddress:   r.FormValue("ip_address"),
		UserAgent:   r.FormValue("user_agent"),
		Note:        r.FormValue("note"),
		LockMinutes: lockMinutes,
	}
	if notes := r.FormValue("resolution_notes"); notes != "" {
		input.ResolutionNotes = &notes
	}

	file, header, err := r.FormFile("proof_photo")
	if errors.Is(err, http.ErrMissingFile) {
		return input, nil, true
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_proof_photo"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, h.proofs.MaxBytes()+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_proof_photo"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	proof, err := h.proofs.Store(ticketID, header.Filename, content)
	if errors.Is(err, errInvalidProofImage) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"errors": map[string]string{"proof_photo": "Bukti harus berupa gambar JPG, PNG, atau WebP, maksimal 5 MB dan 8000 x 8000 piksel."},
		})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ticket_proof_storage_failed"})
		return repository.ResolveAdminTicketInput{}, nil, false
	}
	input.Proof = &proof
	return input, &proof, true
}

func parseInt64Form(value string) (int64, bool) {
	if strings.TrimSpace(value) == "" {
		return 0, true
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	return parsed, err == nil
}

func parseIntForm(value string) (int, bool) {
	if strings.TrimSpace(value) == "" {
		return 0, true
	}
	parsed, err := strconv.Atoi(value)
	return parsed, err == nil
}
