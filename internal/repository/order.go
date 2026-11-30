package repository

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateOrder(ctx context.Context, db DBTX, userID int64, totalKobo uint64, status model.Status) (*model.Order, error) {
	order := &model.Order{}

	query := `
	INSERT INTO orders (user_id, total_kobo, status) VALUES ($1, $2, $3) 
	RETURNING id, user_id, total_kobo, status, created_at, cancelled_at
`

	err := db.QueryRow(ctx, query, userID, totalKobo, status).Scan(

		&order.ID,
		&order.UserId,
		&order.TotalKobo,
		&order.Status,
		&order.CreatedAt,
		&order.CancelledAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrOrderNotFound
		}
		return nil, err
	}

	return order, nil
}

func (r *Repository) CreateOrderItem(ctx context.Context, db DBTX, item model.OrderItem) (*model.OrderItem, error) {
	orderItem := &model.OrderItem{}

	query := `
INSERT INTO order_items (order_id, product_id, quantity, unit_price_kobo) 
VALUES ($1, $2, $3, $4) 
RETURNING id, order_id, product_id, quantity, unit_price_kobo
`

	err := db.QueryRow(ctx, query, item.OrderId, item.ProductId, item.Quantity, item.UnitPriceKobo).Scan(
		&orderItem.ID,
		&orderItem.OrderId,
		&orderItem.ProductId,
		&orderItem.Quantity,
		&orderItem.UnitPriceKobo,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrOrderNotFound
		}
		return nil, err
	}
	return orderItem, nil
}

func (r *Repository) GetOrders(ctx context.Context) ([]*model.Order, error) {
	query := `
		SELECT 
			o.id, o.user_id, o.total_kobo, o.status, o.created_at, o.cancelled_at, 
			oi.id AS item_id, oi.product_id, oi.quantity, oi.unit_price_kobo
		FROM orders o
		LEFT JOIN order_items oi ON o.id = oi.order_id
		ORDER BY o.created_at DESC, oi.id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]*model.Order, 0)
	orderMap := make(map[int64]*model.Order)

	for rows.Next() {
		var (
			o             model.Order
			itemID        *int64
			productID     *int64
			quantity      *int
			unitPriceKobo *uint64
		)

		err := rows.Scan(
			&o.ID,
			&o.UserId,
			&o.TotalKobo,
			&o.Status,
			&o.CreatedAt,
			&o.CancelledAt,
			&itemID,
			&productID,
			&quantity,
			&unitPriceKobo,
		)
		if err != nil {
			return nil, err
		}

		existingOrder, exists := orderMap[o.ID]
		if !exists {
			o.Items = make([]model.OrderItem, 0)
			existingOrder = &o

			orderMap[o.ID] = existingOrder
			orders = append(orders, existingOrder)
		}
		if itemID != nil {
			existingOrder.Items = append(existingOrder.Items, model.OrderItem{
				ID:            *itemID,
				OrderId:       existingOrder.ID,
				ProductId:     *productID,
				Quantity:      *quantity,
				UnitPriceKobo: *unitPriceKobo,
			})
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *Repository) GetOrder(ctx context.Context, id int) (*model.Order, error) {
	query := `
		SELECT 
			o.id, o.user_id, o.total_kobo, o.status, o.created_at, o.cancelled_at, 
			oi.id AS item_id, oi.product_id, oi.quantity, oi.unit_price_kobo
		FROM orders o
		LEFT JOIN order_items oi ON o.id = oi.order_id
		WHERE o.id = $1
	`

	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var order *model.Order

	for rows.Next() {

		var (
			o             model.Order
			itemID        *int64
			productID     *int64
			quantity      *int
			unitPriceKobo *uint64
		)

		err := rows.Scan(
			&o.ID,
			&o.UserId,
			&o.TotalKobo,
			&o.Status,
			&o.CreatedAt,
			&o.CancelledAt,
			&itemID,
			&productID,
			&quantity,
			&unitPriceKobo,
		)
		if err != nil {
			return nil, err
		}

		if order == nil {
			order = &o
			order.Items = []model.OrderItem{}
		}

		if itemID != nil {
			order.Items = append(order.Items, model.OrderItem{
				ID:            *itemID,
				OrderId:       order.ID,
				ProductId:     *productID,
				Quantity:      *quantity,
				UnitPriceKobo: *unitPriceKobo,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if order == nil {
		return nil, apperror.ErrOrderNotFound
	}

	return order, nil
}

func (r *Repository) GetOrderForUpdate(ctx context.Context, db DBTX, orderID int) (*model.Order, error) {
	order := &model.Order{}
	query := `
SELECT id, user_id, total_kobo, status, created_at, cancelled_at
FROM orders
WHERE id = $1
FOR UPDATE
`

	err := db.QueryRow(ctx, query, orderID).Scan(
		&order.ID,
		&order.UserId,
		&order.TotalKobo,
		&order.Status,
		&order.CreatedAt,
		&order.CancelledAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrOrderNotFound
		}

		return nil, err
	}

	return order, nil

}

func (r *Repository) CancelOrder(ctx context.Context, id int, db DBTX) (*model.Order, error) {
	// Im supposed to actually check and lock the row before updating it. But I'm looking forward to doing it in the service layer just like you mentioned for the create order.
	order := &model.Order{}

	query := `UPDATE orders 
	SET status = 'cancelled', cancelled_at = NOW() 
	WHERE id = $1

	RETURNING id, user_id, total_kobo, status, created_at, cancelled_at
	`

	err := db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.UserId,
		&order.TotalKobo,
		&order.Status,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrOrderNotFound
		}
		return nil, err
	}

	return order, nil
}

func (r *Repository) TopProducts(ctx context.Context, limit, offset int) ([]*model.TopProduct, error) {

	query := `
		SELECT 
			p.id AS product_id, p.name AS product_name , p.sku, p.price_kobo AS unit_price, COUNT(
				CASE WHEN p.deleted_at IS NULL THEN 1 END
			) AS active_products,
			COUNT(oi.id) AS order_count, SUM(oi.quantity) AS total_sold
		FROM products p
		LEFT JOIN order_items oi ON p.id = oi.product_id
		LEFT JOIN orders o ON oi.order_id = o.id
		WHERE p.deleted_at IS NULL AND o.status IN ('pending', 'confirmed')
		GROUP BY p.id
		ORDER BY total_sold DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]*model.TopProduct, 0)

	for rows.Next() {
		var p model.TopProduct

		err := rows.Scan(
			&p.ProductId,
			&p.ProductName,
			&p.Sku,
			&p.UnitPrice,
			&p.ActiveProducts,
			&p.OrderCount,
			&p.TotalSold,
		)
		if err != nil {
			return nil, err
		}

		products = append(products, &p)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *Repository) GetOrderItems(ctx context.Context, orderId int, db DBTX) ([]*model.OrderItem, error) {
	query := `
	SELECT id, order_id, product_id, quantity, unit_price_kobo

	FROM order_items 
	WHERE order_id = $1
	`

	rows, err := db.Query(ctx, query, orderId)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := make([]*model.OrderItem, 0)

	for rows.Next() {
		var i model.OrderItem

		err := rows.Scan(
			&i.ID,
			&i.OrderId,
			&i.ProductId,
			&i.Quantity,
			&i.UnitPriceKobo,
		)

		if err != nil {
			return nil, err
		}

		items = append(items, &i)

		if err = rows.Err(); err != nil {
			return nil, err
		}
	}

	return items, nil
}
