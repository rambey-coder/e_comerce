package model

import "time"

type Inventory struct {
	ProductID int64     `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Reserved  int       `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
}

type InventoryRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64   `json:"quantity"`
}
