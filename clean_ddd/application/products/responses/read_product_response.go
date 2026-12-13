package responses

import (
	"clean_ddd_module/domain/products/domain_models"
)

type ReadProductResponse struct {
	ID          string
	Name        string
	Description string
	SKU         string
	Price       int64
	Status      string
}

func NewReadProductResponse(product *domain_models.Product) ReadProductResponse {
	return ReadProductResponse{
		ID:          product.ID().String(),
		Name:        product.Name(),
		Description: product.Description(),
		SKU:         product.SKU(),
		Price:       product.Price().Amount(),
		Status:      product.Status().String(),
	}
}
