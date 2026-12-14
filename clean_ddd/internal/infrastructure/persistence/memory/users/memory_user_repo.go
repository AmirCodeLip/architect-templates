package users

import (
	"clean_ddd_module/internal/domain/users"
	"clean_ddd_module/internal/domain/users/domain_models"
	uerrors "clean_ddd_module/internal/domain/users/errors"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"context"
	"sync"
)

type MemoryUserRepo struct {
	mu         sync.RWMutex
	storeID    map[uvo.UserID]*domain_models.User
	storeEmail map[uvo.Email]*domain_models.User
	storePhone map[uvo.Phone]*domain_models.User
}

func NewMemoryUserRepo() users.IUserRepository {
	return &MemoryUserRepo{
		storeID:    make(map[uvo.UserID]*domain_models.User),
		storeEmail: make(map[uvo.Email]*domain_models.User),
		storePhone: make(map[uvo.Phone]*domain_models.User),
	}
}

func (r *MemoryUserRepo) FindByID(ctx context.Context, id uvo.UserID) (*domain_models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rl, ok := r.storeID[id]
	if !ok {
		return nil, uerrors.ErrUserNotFound
	}
	return rl, nil
}

func (r *MemoryUserRepo) FindByEmail(ctx context.Context, email uvo.Email) (*domain_models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rl, ok := r.storeEmail[email]
	if !ok {
		return nil, uerrors.ErrUserNotFound
	}
	return rl, nil
}

func (r *MemoryUserRepo) Add(ctx context.Context, user *domain_models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.storeID[user.ID()]; exists {
		return uerrors.ErrUserAlreadyRegistered
	}
	if email := user.Email(); email != nil {
		if _, exists := r.storeEmail[*email]; exists {
			return uerrors.ErrUserAlreadyRegistered
		}
	}
	if phone := user.Phone(); phone != nil {
		if _, exists := r.storePhone[*phone]; exists {
			return uerrors.ErrUserAlreadyRegistered
		}
	}
	r.storeID[user.ID()] = user
	phone := user.Phone()
	if phone != nil {
		r.storePhone[*phone] = user
	}
	email := user.Email()
	if email != nil {
		r.storeEmail[*email] = user
	}
	return nil
}

func (r *MemoryUserRepo) ListAll(ctx context.Context) ([]*domain_models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain_models.User, 0, len(r.storeID))
	for _, rl := range r.storeID {
		out = append(out, rl)
	}
	return out, nil
}

func (r *MemoryUserRepo) FindByIdentifier(ctx context.Context, identifier uvo.Identifier) (*domain_models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var (
		user *domain_models.User
		ok   bool
	)

	switch id := identifier.(type) {
	case uvo.EmailIdentifier:
		user, ok = r.storeEmail[id.Email]
	case *uvo.EmailIdentifier:
		user, ok = r.storeEmail[id.Email]

	case uvo.PhoneIdentifier:
		user, ok = r.storePhone[id.Phone]
	case *uvo.PhoneIdentifier:
		user, ok = r.storePhone[id.Phone]

	default:
		return nil, uerrors.ErrInvalidIdentifier
	}

	if !ok {
		return nil, uerrors.ErrUserNotFound
	}

	return user, nil
}
