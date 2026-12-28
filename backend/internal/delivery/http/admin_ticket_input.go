package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"it-helpdesk-ticketing-golang/backend/internal/repository"
)

type adminTicketUpdateRequest struct {
	ActorID              int64           `json:"actor_id"`
	ActorName            string          `json:"actor_name"`
	ActorType            string          `json:"actor_type"`
	IPAddress            string          `json:"ip_address"`
	UserAgent            string          `json:"user_agent"`
	StatusID             json.RawMessage `json:"status_id"`
	PriorityID           json.RawMessage `json:"priority_id"`
	DepartmentID         json.RawMessage `json:"department_id"`
	DepartmentIDProvided json.RawMessage `json:"department_id_provided"`
	PICID                json.RawMessage `json:"pic_id"`
	ResolutionNotes      json.RawMessage `json:"resolution_notes"`
	Note                 json.RawMessage `json:"note"`
	LockMinutes          int             `json:"lock_minutes"`
}

type adminTicketReopenRequest struct {
	ActorID   int64           `json:"actor_id"`
	ActorName string          `json:"actor_name"`
	ActorType string          `json:"actor_type"`
	Note      json.RawMessage `json:"note"`
	IPAddress string          `json:"ip_address"`
	UserAgent string          `json:"user_agent"`
}

func decodeAdminTicketUpdate(r *http.Request) (repository.UpdateAdminTicketInput, map[string]string, error) {
	var request adminTicketUpdateRequest
	if err := decodeStrictJSON(r, &request); err != nil {
		return repository.UpdateAdminTicketInput{}, nil, err
	}

	input := repository.UpdateAdminTicketInput{
		ActorID:     request.ActorID,
		ActorName:   request.ActorName,
		ActorType:   request.ActorType,
		IPAddress:   request.IPAddress,
		UserAgent:   request.UserAgent,
		LockMinutes: request.LockMinutes,
	}
	validationErrors := make(map[string]string)
	statusID, _ := parseTicketInputID(request.StatusID, false)
	if statusID != nil {
		input.StatusID = *statusID
	}
	if input.StatusID < 1 {
		validationErrors["status_id"] = "Pilih status tiket."
	}
	var valid bool
	if input.PriorityID, valid = parseTicketInputID(request.PriorityID, true); request.PriorityIDPresent() && !valid {
		validationErrors["priority_id"] = "Prioritas tiket tidak valid."
	}
	if input.DepartmentID, valid = parseTicketInputID(request.DepartmentID, true); request.DepartmentIDPresent() && !valid {
		validationErrors["department_id"] = "Departemen tiket tidak valid."
	}
	if input.PICID, valid = parseTicketInputID(request.PICID, true); request.PICIDPresent() && !valid {
		validationErrors["pic_id"] = "PIC tiket tidak valid."
	}
	if len(request.DepartmentIDProvided) > 0 {
		input.DepartmentIDProvided = true
		if err := json.Unmarshal(request.DepartmentIDProvided, &input.DepartmentIDProvided); err != nil {
			validationErrors["department_id"] = "Departemen tiket tidak valid."
		}
	}
	if input.ResolutionNotes, valid = parseTicketInputString(request.ResolutionNotes); request.ResolutionNotesPresent() && !valid {
		validationErrors["resolution_notes"] = "Ringkasan penyelesaian harus berupa teks."
	}
	note, valid := parseTicketInputString(request.Note)
	if request.NotePresent() && !valid {
		validationErrors["note"] = "Catatan harus berupa teks."
	}
	if note != nil {
		input.Note = *note
	}
	return input, validationErrors, nil
}

func decodeAdminTicketReopen(r *http.Request) (repository.ReopenAdminTicketInput, map[string]string, error) {
	var request adminTicketReopenRequest
	if err := decodeStrictJSON(r, &request); err != nil {
		return repository.ReopenAdminTicketInput{}, nil, err
	}
	input := repository.ReopenAdminTicketInput{
		ActorID:   request.ActorID,
		ActorName: request.ActorName,
		ActorType: request.ActorType,
		IPAddress: request.IPAddress,
		UserAgent: request.UserAgent,
	}
	if request.NotePresent() {
		note, valid := parseTicketInputString(request.Note)
		if !valid {
			return input, map[string]string{"note": "Catatan harus berupa teks."}, nil
		}
		if note != nil {
			input.Note = *note
		}
	}
	return input, nil, nil
}

func decodeStrictJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request contains trailing JSON data")
	}
	return nil
}

func parseTicketInputID(raw json.RawMessage, optional bool) (*int64, bool) {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return nil, optional
	}
	var text string
	if value[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return nil, false
		}
	} else {
		text = value
	}
	if strings.TrimSpace(text) == "" {
		return nil, optional
	}
	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return nil, false
	}
	return &id, true
}

func parseTicketInputString(raw json.RawMessage) (*string, bool) {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return nil, true
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, false
	}
	return &text, true
}

func (r adminTicketUpdateRequest) PriorityIDPresent() bool {
	return len(r.PriorityID) > 0
}

func (r adminTicketUpdateRequest) DepartmentIDPresent() bool {
	return len(r.DepartmentID) > 0
}

func (r adminTicketUpdateRequest) PICIDPresent() bool {
	return len(r.PICID) > 0
}

func (r adminTicketUpdateRequest) ResolutionNotesPresent() bool {
	return len(r.ResolutionNotes) > 0
}

func (r adminTicketUpdateRequest) NotePresent() bool {
	return len(r.Note) > 0
}

func (r adminTicketReopenRequest) NotePresent() bool {
	return len(r.Note) > 0
}
