package products

import (
	"context"
	"fmt"

	"clean_ddd_module/application/products/commands"
	"clean_ddd_module/application/products/responses"
	"clean_ddd_module/domain/products"
	pvo "clean_ddd_module/domain/products/value_objects"
)

type DeleteProductHandler struct {
	productRepo products.IProductRepository
}

func NewDeleteProductHandler(productRepo products.IProductRepository) *DeleteProductHandler {
	return &DeleteProductHandler{productRepo: productRepo}
}

func (h *DeleteProductHandler) Handle(ctx context.Context, cmd commands.DeleteProductCommand) (*responses.DeleteProductResponse, error) {
	id, err := pvo.NewProductID(cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := h.productRepo.Delete(ctx, id); err != nil {
		return nil, fmt.Errorf("delete product: %w", err)
	}
	return &responses.DeleteProductResponse{ID: id.String(), Deleted: true}, nil
}
