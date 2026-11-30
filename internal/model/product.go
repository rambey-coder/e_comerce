package model

import "time"

type Product struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Sku       string     `json:"sku"`
	PriceKobo uint64     `json:"price_kobo"`
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type ProductRequest struct {
	Name      string `json:"name"`
	Sku       string `json:"sku"`
	PriceKobo uint64 `json:"price_kobo"`
}

type ProductWithStock struct {
	Product
	Quantity int `json:"quantity"`
}

type ProductWithInventoryRequest struct {
	ProductRequest
	Quantity int64 `json:"quantity"`
}
