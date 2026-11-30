package model

type TopProduct struct {
	ProductId      int64  `json:"product_id"`
	ProductName    string `json:"product_name"`
	Quantity       int64  `json:"quantity"`
	Sku            string `json:"sku"`
	UnitPrice      uint64 `json:"unit_price"`
	UnitSold       int64  `json:"unit_sold"`
	ActiveProducts int64  `json:"active_products"`
	OrderCount     int64  `json:"order_count"`
	TotalSold      int64  `json:"total_sold"`
}

