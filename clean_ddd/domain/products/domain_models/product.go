package domain_models

import (
	"clean_ddd_module/domain/products/enums"
	"clean_ddd_module/domain/products/errors"
	pvo "clean_ddd_module/domain/products/value_objects"
	"clean_ddd_module/pkg"
)

type Product struct {
	pkg.AggregateRoot[pvo.ProductID]
	name        string
	description string
	sku         string
	price       pvo.Money
	status      enums.ProductStatus
}

func NewProduct(
	id pvo.ProductID,
	name string,
	description string,
	sku string,
	price pvo.Money,
	status enums.ProductStatus,
) (*Product, error) {
	if name == "" {
		return nil, errors.ErrInvalidProduct
	}
	if sku == "" {
		return nil, errors.ErrInvalidProduct
	}
	return &Product{
		AggregateRoot: pkg.NewAggregateRoot(id),
		name:          name,
		description:   description,
		sku:           sku,
		price:         price,
		status:        status,
	}, nil
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) Description() string {
	return p.description
}

func (p *Product) SKU() string {
	return p.sku
}

func (p *Product) Price() pvo.Money {
	return p.price
}

func (p *Product) Status() enums.ProductStatus {
	return p.status
}

func (p *Product) Update(name string, description string, sku string, price pvo.Money, status enums.ProductStatus) error {
	if name == "" || sku == "" {
		return errors.ErrInvalidProduct
	}
	p.name = name
	p.description = description
	p.sku = sku
	p.price = price
	p.status = status
	p.IncrementVersion()
	return nil
}
