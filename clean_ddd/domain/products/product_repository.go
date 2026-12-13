package products

import (
	"context"

	"clean_ddd_module/domain/products/domain_models"
	pvo "clean_ddd_module/domain/products/value_objects"
)

type IProductRepository interface {
	FindByID(ctx context.Context, id pvo.ProductID) (*domain_models.Product, error)
	FindBySKU(ctx context.Context, sku string) (*domain_models.Product, error)
	ListAll(ctx context.Context) ([]*domain_models.Product, error)
	Add(ctx context.Context, product *domain_models.Product) error
	Update(ctx context.Context, product *domain_models.Product) error
	Delete(ctx context.Context, id pvo.ProductID) error
}
