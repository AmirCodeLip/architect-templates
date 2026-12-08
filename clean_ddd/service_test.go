package service

import (
	"testing"
)

func TestAccessCheck(t *testing.T) {
	// userRepo := persistence.NewMemoryUserRepo()
	// roleRepo := persistence.NewMemoryRoleRepo()

	// admin, _ := role.NewRole("admin", "Admin")
	// admin.Grant(role.NewPermission("invoice", "write"))
	// _ = roleRepo.Save(context.Background(), admin)

	// email, _ := user.NewEmail("bob@example.com")
	// u, _ := user.NewUser(user.GenerateUserID(), email, "Bob")
	// u.AssignRole(admin.ID())
	// _ = userRepo.Save(context.Background(), u)

	// svc := access.NewAccessService(userRepo, roleRepo)

	// err := svc.Check(context.Background(), u.ID(), role.NewPermission("invoice", "write"))
	// if err != nil {
	// 	t.Fatalf("expected access granted, got %v", err)
	// }

	// err = svc.Check(context.Background(), u.ID(), role.NewPermission("invoice", "delete"))
	// if !errors.Is(err, access.ErrPermissionDenied) {
	// 	t.Fatalf("expected permission denied, got %v", err)
	// }
}
