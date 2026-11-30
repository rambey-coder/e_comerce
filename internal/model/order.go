package model

import (
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
)

type Order struct {
	ID          int64       `json:"id"`
	UserId      int64       `json:"user_id"`
	TotalKobo   uint64      `json:"total_kobo"`
	Items       []OrderItem `json:"items,omitempty"`
	Status      Status      `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	CancelledAt *time.Time  `json:"cancelled_at"`
}

type OrderItem struct {
	ID            int64  `json:"id"`
	OrderId       int64  `json:"order_id"`
	ProductId     int64  `json:"product_id"`
	Quantity      int    `json:"quantity"`
	UnitPriceKobo uint64 `json:"unit_price_kobo"`
}

type CreateOrderRequest struct {
	Items []OrderItemReq `json:"items"`
}

type OrderItemReq struct {
	ProductId int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type PlaceOrderRes struct {
	ID        int64       `json:"id"`
	Status    int         `json:"status"`
	Items     []OrderItem `json:"items,omitempty"`
	TotalKobo uint64      `json:"total_kobo"`
	Body      []byte      `json:"Body"`
}
