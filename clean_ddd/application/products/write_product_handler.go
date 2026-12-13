package products

import (
	"context"
	"fmt"

	"clean_ddd_module/application/products/commands"
	"clean_ddd_module/application/products/responses"
	"clean_ddd_module/domain/products"
	"clean_ddd_module/domain/products/domain_models"
	pvo "clean_ddd_module/domain/products/value_objects"
)

type WriteProductHandler struct {
	productRepo products.IProductRepository
}

func NewWriteProductHandler(productRepo products.IProductRepository) *WriteProductHandler {
	return &WriteProductHandler{productRepo: productRepo}
}

func (h *WriteProductHandler) Handle(ctx context.Context, cmd commands.WriteProductCommand) (*responses.WriteProductResponse, error) {
	price, err := pvo.NewMoney(cmd.Price)
	if err != nil {
		return nil, fmt.Errorf("new money: %w", err)
	}

	if cmd.ID == "" {
		id := pvo.GenerateProductID()
		product, err := domain_models.NewProduct(id, cmd.Name, cmd.Description, cmd.SKU, price, cmd.Status)
		if err != nil {
			return nil, fmt.Errorf("new product: %w", err)
		}
		if err := h.productRepo.Add(ctx, product); err != nil {
			return nil, fmt.Errorf("add product: %w", err)
		}
		return &responses.WriteProductResponse{ID: id.String()}, nil
	}

	id, err := pvo.NewProductID(cmd.ID)
	if err != nil {
		return nil, err
	}
	product, err := h.productRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}
	if err := product.Update(cmd.Name, cmd.Description, cmd.SKU, price, cmd.Status); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	if err := h.productRepo.Update(ctx, product); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return &responses.WriteProductResponse{ID: id.String()}, nil
}
