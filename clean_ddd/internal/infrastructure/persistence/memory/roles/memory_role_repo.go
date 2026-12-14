package memory_repositories

import (
	"clean_ddd_module/internal/domain/roles"
	"clean_ddd_module/internal/domain/roles/domain_models"
	rvo "clean_ddd_module/internal/domain/roles/value_objects"
	"context"
	"errors"
	"sync"
)

type MemoryRoleRepo struct {
	mu    sync.RWMutex
	store map[rvo.RoleID]*domain_models.Role
}

func NewMemoryRoleRepo() roles.RoleRepository {
	return &MemoryRoleRepo{store: make(map[rvo.RoleID]*domain_models.Role)}
}

func (r *MemoryRoleRepo) FindByID(ctx context.Context, id rvo.RoleID) (*domain_models.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rl, ok := r.store[id]
	if !ok {
		return nil, errors.New("role not found")
	}
	return rl, nil
}

func (r *MemoryRoleRepo) Save(ctx context.Context, rl *domain_models.Role) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[rl.ID()] = rl
	return nil
}

func (r *MemoryRoleRepo) ListAll(ctx context.Context) ([]*domain_models.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain_models.Role, 0, len(r.store))
	for _, rl := range r.store {
		out = append(out, rl)
	}
	return out, nil
}
