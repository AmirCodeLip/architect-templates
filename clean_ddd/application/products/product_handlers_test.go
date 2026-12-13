package products_test

import (
	"context"
	"testing"

	productapplication "clean_ddd_module/application/products"
	"clean_ddd_module/application/products/commands"
	"clean_ddd_module/domain/products/enums"
	memoryproducts "clean_ddd_module/infrastructure/persistence/memory/products"
)

func TestProductWriteReadDeleteHandlers(t *testing.T) {
	ctx := context.Background()
	repo := memoryproducts.NewMemoryProductRepo()
	write := productapplication.NewWriteProductHandler(repo)

	written, err := write.Handle(ctx, commands.WriteProductCommand{
		Name:        "Monitor",
		Description: "27-inch display",
		SKU:         "MON-27",
		Price:       30000,
		Status:      enums.ProductStatusActive,
	})
	if err != nil {
		t.Fatal(err)
	}

	read := productapplication.NewReadProductHandler(repo)
	found, err := read.Handle(ctx, commands.ReadProductCommand{SKU: "MON-27"})
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != written.ID || found.Name != "Monitor" {
		t.Fatalf("unexpected read response: %+v", found)
	}

	deleteHandler := productapplication.NewDeleteProductHandler(repo)
	deleted, err := deleteHandler.Handle(ctx, commands.DeleteProductCommand{ID: written.ID})
	if err != nil {
		t.Fatal(err)
	}
	if !deleted.Deleted {
		t.Fatal("expected product to be deleted")
	}
}
