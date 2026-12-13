package commands

import "clean_ddd_module/domain/products/enums"

type WriteProductCommand struct {
	ID          string
	Name        string
	Description string
	SKU         string
	Price       int64
	Status      enums.ProductStatus
}
