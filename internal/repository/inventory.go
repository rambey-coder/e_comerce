package repository

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateInventory(ctx context.Context, req model.InventoryRequest, db DBTX) (*model.Inventory, error) {
	inventory := &model.Inventory{}

	query := `
	INSERT INTO inventory (product_id, quantity)
	VALUES($1, $2)
	RETURNING product_id, quantity, reserved, updated_at;
	`

	err := db.QueryRow(ctx, query, req.ProductID, req.Quantity).Scan(
		&inventory.ProductID,
		&inventory.Quantity,
		&inventory.Reserved,
		&inventory.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrProductAlreadyExist
		}
		return nil, err
	}

	return inventory, nil
}

func (r *Repository) DecrementInventory(ctx context.Context, tx DBTX, productID, qty int64) (bool, error) {

	query := `
	UPDATE inventory
	SET quantity = quantity - $1,
	updated_at = NOW()
	WHERE product_id = $2
	AND quantity >= $1
	`

	cmdTag, err := tx.Exec(ctx, query, qty, productID)
	if err != nil {
		return false, err
	}

	if cmdTag.RowsAffected() == 0 {
		return false, apperror.ErrInsufficientStock
	}

	return true, nil

}

func (r *Repository) IncrementInventory(ctx context.Context, productID, qty int, db DBTX) (bool, error) {

	query := `
	UPDATE inventory
	SET quantity = quantity + $1,
	updated_at = NOW()
	WHERE product_id = $2
	`

	cmdTag, err := db.Exec(ctx, query, qty, productID)
	if err != nil {
		return false, err
	}

	if cmdTag.RowsAffected() == 0 {
		return false, apperror.ErrProductNotFound
	}

	return true, nil
}

func (r *Repository) ReserveInventory(ctx context.Context, productID, qty int, db DBTX) (bool, error) {

	var productExists bool

	query := `
	SELECT EXISTS(
	SELECT 1 
	FROM inventory 
	WHERE product_id=$1
	);
	`

	err := db.QueryRow(ctx, query, productID).Scan(&productExists)
	if err != nil {
		return false, err
	}

	if !productExists {
		return false, apperror.ErrProductNotFound
	}

	query = `
	UPDATE inventory
	SET reserved = reserved + $1,
	updated_at = NOW()
	WHERE product_id = $2
	AND quantity - reserved >= $1
	`

	cmdTag, err := db.Exec(ctx, query, qty, productID)
	if err != nil {
		return false, err
	}

	if cmdTag.RowsAffected() == 0 {
		return false, apperror.ErrInsufficientStock
	}

	return true, nil
}
