package domain_models_test

import (
	"testing"

	"clean_ddd_module/domain/products/domain_models"
	"clean_ddd_module/domain/products/enums"
	pvo "clean_ddd_module/domain/products/value_objects"
)

func TestNewProductPreservesProperties(t *testing.T) {
	id := pvo.GenerateProductID()
	price, err := pvo.NewMoney(1250)
	if err != nil {
		t.Fatal(err)
	}
	product, err := domain_models.NewProduct(id, "Keyboard", "Mechanical keyboard", "KB-001", price, enums.ProductStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	if !product.ID().Equals(id) {
		t.Fatalf("product ID = %v, want %v", product.ID(), id)
	}
	if product.Name() != "Keyboard" || product.SKU() != "KB-001" || product.Price().Amount() != 1250 {
		t.Fatalf("unexpected product properties: %+v", product)
	}
}
