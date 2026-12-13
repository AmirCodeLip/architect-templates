package products

import (
	"context"
	"sync"

	domainproducts "clean_ddd_module/domain/products"
	"clean_ddd_module/domain/products/domain_models"
	producterrors "clean_ddd_module/domain/products/errors"
	pvo "clean_ddd_module/domain/products/value_objects"
)

type MemoryProductRepo struct {
	mu       sync.RWMutex
	storeID  map[pvo.ProductID]*domain_models.Product
	storeSKU map[string]*domain_models.Product
}

func NewMemoryProductRepo() domainproducts.IProductRepository {
	return &MemoryProductRepo{
		storeID:  make(map[pvo.ProductID]*domain_models.Product),
		storeSKU: make(map[string]*domain_models.Product),
	}
}

func (r *MemoryProductRepo) FindByID(ctx context.Context, id pvo.ProductID) (*domain_models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, ok := r.storeID[id]
	if !ok {
		return nil, producterrors.ErrProductNotFound
	}
	return product, nil
}

func (r *MemoryProductRepo) FindBySKU(ctx context.Context, sku string) (*domain_models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, ok := r.storeSKU[sku]
	if !ok {
		return nil, producterrors.ErrProductNotFound
	}
	return product, nil
}

func (r *MemoryProductRepo) ListAll(ctx context.Context) ([]*domain_models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	products := make([]*domain_models.Product, 0, len(r.storeID))
	for _, product := range r.storeID {
		products = append(products, product)
	}
	return products, nil
}

func (r *MemoryProductRepo) Add(ctx context.Context, product *domain_models.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.storeID[product.ID()]; exists {
		return producterrors.ErrProductAlreadyExists
	}
	if _, exists := r.storeSKU[product.SKU()]; exists {
		return producterrors.ErrProductAlreadyExists
	}
	r.storeID[product.ID()] = product
	r.storeSKU[product.SKU()] = product
	return nil
}

func (r *MemoryProductRepo) Update(ctx context.Context, product *domain_models.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, exists := r.storeID[product.ID()]
	if !exists {
		return producterrors.ErrProductNotFound
	}
	if old.SKU() != product.SKU() {
		if _, skuExists := r.storeSKU[product.SKU()]; skuExists {
			return producterrors.ErrProductAlreadyExists
		}
		delete(r.storeSKU, old.SKU())
		r.storeSKU[product.SKU()] = product
	}
	r.storeID[product.ID()] = product
	return nil
}

func (r *MemoryProductRepo) Delete(ctx context.Context, id pvo.ProductID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	product, exists := r.storeID[id]
	if !exists {
		return producterrors.ErrProductNotFound
	}
	delete(r.storeSKU, product.SKU())
	delete(r.storeID, id)
	return nil
}
