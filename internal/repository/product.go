package repository

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateProduct(ctx context.Context, req model.ProductRequest, db DBTX) (*model.Product, error) {
	product := &model.Product{}

	query := ` 
INSERT INTO products (
name, 
sku, 
price_kobo
)
VALUES ($1, $2, $3) 
RETURNING id, name, sku, price_kobo, created_at, deleted_at
	`

	err := db.QueryRow(ctx, query, req.Name, req.Sku, req.PriceKobo).Scan(

		&product.ID,
		&product.Name,
		&product.Sku,
		&product.PriceKobo,
		&product.CreatedAt,
		&product.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return product, nil
}

func (r *Repository) GetProductsWithStock(ctx context.Context) ([]*model.ProductWithStock, error) {
	products := make([]*model.ProductWithStock, 0)

	query := `
		SELECT p.id, p.name, p.sku, p.price_kobo, i.quantity, p.created_at, p.deleted_at

		FROM products p

		LEFT JOIN inventory i 
		ON p.id = i.product_id
		WHERE p.deleted_at IS NULL;
	`

	rows, err := r.db.Query(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	for rows.Next() {
		item := &model.ProductWithStock{}
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Sku,
			&item.PriceKobo,
			&item.Quantity,
			&item.CreatedAt,
			&item.DeletedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, item)

	}

	return products, nil
}

func (r *Repository) GetProductsWithStockByID(ctx context.Context, id int) (*model.ProductWithStock, error) {
	item := &model.ProductWithStock{}

	query := `
		SELECT p.id, p.name, p.sku, p.price_kobo, i.quantity, p.created_at, p.deleted_at

		FROM products p
		LEFT JOIN inventory i 
		ON p.id = i.product_id
		WHERE p.id = $1 
		AND p.deleted_at IS NULL;
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Sku,
		&item.PriceKobo,
		&item.Quantity,
		&item.CreatedAt,
		&item.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrProductNotFound
		}
		return nil, err
	}

	return item, nil
}

func (r *Repository) GetProductActivePrice(ctx context.Context, id int64, db DBTX) (*model.Product, error) {
	item := &model.Product{}

	query := `
SELECT id, name, price_kobo, created_at, deleted_at 
FROM products 
WHERE id = $1
AND deleted_at IS NULL
`
	err := db.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.PriceKobo,
		&item.CreatedAt,
		&item.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrProductNotFound
		}
		return nil, err
	}
	return item, nil
}
