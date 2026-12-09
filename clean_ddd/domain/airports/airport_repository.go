package airports

import (
	domain_models "clean_ddd_module/domain/airports/domain_models"
	"context"
)

type AirportRepository interface {
	Add(ctx context.Context, airport *domain_models.Airport) error
	FindByCode(ctx context.Context, code string) (*domain_models.Airport, error)
	ListAll(ctx context.Context) ([]*domain_models.Airport, error)
}
