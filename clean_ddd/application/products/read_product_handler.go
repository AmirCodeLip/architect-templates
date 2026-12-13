package products

import (
	"context"

	"clean_ddd_module/application/products/commands"
	"clean_ddd_module/application/products/responses"
	"clean_ddd_module/domain/products"
	"clean_ddd_module/domain/products/domain_models"
	producterrors "clean_ddd_module/domain/products/errors"
	pvo "clean_ddd_module/domain/products/value_objects"
)

type ReadProductHandler struct {
	productRepo products.IProductRepository
}

func NewReadProductHandler(productRepo products.IProductRepository) *ReadProductHandler {
	return &ReadProductHandler{productRepo: productRepo}
}

func (h *ReadProductHandler) Handle(ctx context.Context, cmd commands.ReadProductCommand) (*responses.ReadProductResponse, error) {
	var (
		product *domain_models.Product
		err     error
	)

	if cmd.SKU != "" {
		product, err = h.productRepo.FindBySKU(ctx, cmd.SKU)
	} else if cmd.ID != "" {
		id, parseErr := pvo.NewProductID(cmd.ID)
		if parseErr != nil {
			return nil, parseErr
		}
		product, err = h.productRepo.FindByID(ctx, id)
	} else {
		return nil, producterrors.ErrInvalidProduct
	}
	if err != nil {
		return nil, err
	}
	response := responses.NewReadProductResponse(product)
	return &response, nil
}
