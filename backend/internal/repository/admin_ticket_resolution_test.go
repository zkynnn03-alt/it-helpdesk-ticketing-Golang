package repository

import (
	"database/sql"
	"strings"
	"testing"
)

func TestIsResolvableTicketStatusUsesSystemKeys(t *testing.T) {
	tests := []struct {
		name   string
		status ticketStatus
		want   bool
	}{
		{
			name:   "open is resolvable",
			status: ticketStatus{SystemKey: sql.NullString{String: "open", Valid: true}},
			want:   true,
		},
		{
			name:   "in progress is resolvable",
			status: ticketStatus{SystemKey: sql.NullString{String: "in_progress", Valid: true}},
			want:   true,
		},
		{
			name:   "waiting is resolvable",
			status: ticketStatus{SystemKey: sql.NullString{String: "waiting", Valid: true}},
			want:   true,
		},
		{
			name:   "resolved is final",
			status: ticketStatus{SystemKey: sql.NullString{String: "resolved", Valid: true}},
			want:   false,
		},
		{
			name:   "custom status is not resolvable through the proof flow",
			status: ticketStatus{Name: "Vendor Review"},
			want:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isResolvableTicketStatus(test.status); got != test.want {
				t.Fatalf("isResolvableTicketStatus() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestValidateAdminTicketResolutionAcceptsStoredProofMetadata(t *testing.T) {
	input := ResolveAdminTicketInput{
		ActorID:     7,
		ActorName:   "Andi",
		ActorType:   "IT Staff",
		LockMinutes: 30,
		Proof: &ResolutionProof{
			Disk:         "local",
			Path:         "ticket-proofs/42/7d4a9f29-ef30-40d0-a23a-fd83d6c6d0a1.jpg",
			OriginalName: "bukti.jpg",
			MIMEType:     "image/jpeg",
			SizeBytes:    2048,
			Checksum:     strings.Repeat("a", 64),
		},
	}

	if errs := ValidateAdminTicketResolution(42, input); len(errs) != 0 {
		t.Fatalf("ValidateAdminTicketResolution() = %#v, want no errors", errs)
	}
}

func TestValidateAdminTicketResolutionRejectsProofOutsideTicketDirectory(t *testing.T) {
	input := ResolveAdminTicketInput{
		ActorID:     7,
		ActorName:   "Andi",
		ActorType:   "IT Staff",
		LockMinutes: 30,
		Proof: &ResolutionProof{
			Disk:         "local",
			Path:         "ticket-proofs/41/proof.jpg",
			OriginalName: "bukti.jpg",
			MIMEType:     "image/jpeg",
			SizeBytes:    2048,
		},
	}

	errs := ValidateAdminTicketResolution(42, input)
	if _, ok := errs["proof_photo"]; !ok {
		t.Fatalf("validation errors = %#v, want proof_photo error", errs)
	}
}

func TestValidateAdminTicketResolutionEnforcesNoteAndLockLimits(t *testing.T) {
	longNote := strings.Repeat("n", 2001)
	input := ResolveAdminTicketInput{
		ActorID:     7,
		ActorName:   "Andi",
		ActorType:   "IT Staff",
		Note:        longNote,
		LockMinutes: 0,
	}

	errs := ValidateAdminTicketResolution(42, input)
	if _, ok := errs["note"]; !ok {
		t.Errorf("validation errors = %#v, want note error", errs)
	}
	if _, ok := errs["lock_minutes"]; !ok {
		t.Errorf("validation errors = %#v, want lock_minutes error", errs)
	}
}
