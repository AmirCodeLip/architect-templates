package domain_models_test

import (
	"clean_ddd_module/internal/domain/users/domain_models"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"testing"
)

func TestNewUserPreservesID(t *testing.T) {
	email, err := uvo.NewEmail("user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	id := uvo.GenerateUserID()
	user, err := domain_models.NewUser(id, "User", &email, nil, "password-hash")
	if err != nil {
		t.Fatal(err)
	}
	if !user.ID().Equals(id) {
		t.Fatalf("user ID = %v, want %v", user.ID(), id)
	}
}
