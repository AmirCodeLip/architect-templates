package roles_test

import (
	permissions_dm "clean_ddd_module/internal/domain/permissions/domain_models"
	roles_dm "clean_ddd_module/internal/domain/roles/domain_models"
	repo "clean_ddd_module/internal/infrastructure/persistence/memory/roles"
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestSaveRole(t *testing.T) {
	roleRepo := repo.NewMemoryRoleRepo()
	r, err := roles_dm.NewRole(uuid.New(), "Administrator")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	r.Grant(permissions_dm.NewPermission("invoice", "read"))
	if err := roleRepo.Save(context.Background(), r); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := roleRepo.FindByID(context.Background(), r.ID())
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.ID() != r.ID() {
		t.Errorf("id mismatch: want %q, got %q", r.ID(), got.ID())
	}
	if got.Name() != "Administrator" {
		t.Errorf("name mismatch: want %q, got %q", "Administrator", got.Name())
	}
	if !got.Has(permissions_dm.NewPermission("invoice", "read")) {
		t.Error("expected permission invoice:read to be present")
	}
}
