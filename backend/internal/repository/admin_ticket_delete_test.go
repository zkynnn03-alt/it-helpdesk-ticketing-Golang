package repository

import "testing"

func TestValidateAdminTicketDeleteRequiresSuperadminActor(t *testing.T) {
	errs := ValidateAdminTicketDelete(42, DeleteAdminTicketInput{
		ActorID:   7,
		ActorName: "Andi",
		ActorType: "IT Staff",
	})

	if _, ok := errs["actor_type"]; !ok {
		t.Fatalf("validation errors = %#v, want actor_type error", errs)
	}
}

func TestValidateAdminTicketDeleteAcceptsSuperadminActor(t *testing.T) {
	errs := ValidateAdminTicketDelete(42, DeleteAdminTicketInput{
		ActorID:   7,
		ActorName: "Budi",
		ActorType: "Superadmin",
	})

	if len(errs) != 0 {
		t.Fatalf("validation errors = %#v, want none", errs)
	}
}
