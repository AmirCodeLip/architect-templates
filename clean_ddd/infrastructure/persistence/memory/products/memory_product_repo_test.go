package products_test

import (
	"context"
	"errors"
	"testing"

	"clean_ddd_module/domain/products/domain_models"
	"clean_ddd_module/domain/products/enums"
	producterrors "clean_ddd_module/domain/products/errors"
	pvo "clean_ddd_module/domain/products/value_objects"
	memoryproducts "clean_ddd_module/infrastructure/persistence/memory/products"
)

func TestMemoryProductRepoCRUD(t *testing.T) {
	ctx := context.Background()
	repo := memoryproducts.NewMemoryProductRepo()
	id := pvo.GenerateProductID()
	price, _ := pvo.NewMoney(100)
	product, err := domain_models.NewProduct(id, "Mouse", "Wireless mouse", "MS-001", price, enums.ProductStatusActive)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Add(ctx, product); err != nil {
		t.Fatal(err)
	}
	found, err := repo.FindBySKU(ctx, "MS-001")
	if err != nil {
		t.Fatal(err)
	}
	if !found.ID().Equals(id) {
		t.Fatalf("found product ID = %v, want %v", found.ID(), id)
	}

	if err := repo.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, id); !errors.Is(err, producterrors.ErrProductNotFound) {
		t.Fatalf("expected product-not-found after delete, got %v", err)
	}
}
