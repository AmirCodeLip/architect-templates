package roles

import (
	domain_models "clean_ddd_module/internal/domain/roles/domain_models"
	rvo "clean_ddd_module/internal/domain/roles/value_objects"
	"context"
)

type RoleRepository interface {
	FindByID(ctx context.Context, id rvo.RoleID) (*domain_models.Role, error)
	Save(ctx context.Context, role *domain_models.Role) error
	ListAll(ctx context.Context) ([]*domain_models.Role, error)
}
