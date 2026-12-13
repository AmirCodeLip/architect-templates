package enums

type ProductStatus int

const (
	ProductStatusDraft ProductStatus = iota
	ProductStatusActive
	ProductStatusInactive
	ProductStatusOutOfStock
	ProductStatusDiscontinued
)

var productStatuses = map[ProductStatus]string{
	ProductStatusDraft:        "draft",
	ProductStatusActive:       "active",
	ProductStatusInactive:     "inactive",
	ProductStatusOutOfStock:   "out_of_stock",
	ProductStatusDiscontinued: "discontinued",
}

func (s ProductStatus) String() string {
	if name, ok := productStatuses[s]; ok {
		return name
	}
	return "unknown"
}
