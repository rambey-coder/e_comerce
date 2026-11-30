package repository_test

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"e_comerce/internal/repository"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func setupRepoTest(t *testing.T) (*repository.Repository, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	_ = godotenv.Load("../../.env")

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		t.Skip("DB_URL is not set")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, "TRUNCATE idempotency_keys, order_items, orders, inventory, products, users RESTART IDENTITY CASCADE")
	require.NoError(t, err)

	t.Cleanup(func() { pool.Close() })
	return repository.New(pool), pool
}

func TestRepository_OrderAndInventoryTransaction(t *testing.T) {
	repo, pool := setupRepoTest(t)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, model.UserRequest{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Email:     "ada@example.com",
		Role:      model.Member,
	}, "hashed-password")
	require.NoError(t, err)

	var product *model.Product
	err = repo.WithTx(ctx, func(tx pgx.Tx) error {
		var createErr error
		product, createErr = repo.CreateProduct(ctx, model.ProductRequest{
			Name:      "Mechanical Keyboard",
			Sku:       "KB-001",
			PriceKobo: 45000,
		}, tx)
		if createErr != nil {
			return createErr
		}
		_, createErr = repo.CreateInventory(ctx, model.InventoryRequest{
			ProductID: product.ID,
			Quantity:  10,
		}, tx)
		return createErr
	})
	require.NoError(t, err)

	var placedOrder *model.Order
	err = repo.WithTx(ctx, func(tx pgx.Tx) error {
		activeProduct, txErr := repo.GetProductActivePrice(ctx, product.ID, tx)
		if txErr != nil {
			return txErr
		}

		_, txErr = repo.DecrementInventory(ctx, tx, product.ID, 3)
		if txErr != nil {
			return txErr
		}

		total := activeProduct.PriceKobo * 3
		placedOrder, txErr = repo.CreateOrder(ctx, tx, user.ID, total, model.StatusPending)
		if txErr != nil {
			return txErr
		}

		item, txErr := repo.CreateOrderItem(ctx, tx, model.OrderItem{
			OrderId:       placedOrder.ID,
			ProductId:     product.ID,
			Quantity:      3,
			UnitPriceKobo: activeProduct.PriceKobo,
		})
		if txErr != nil {
			return txErr
		}
		placedOrder.Items = append(placedOrder.Items, *item)
		return nil
	})
	require.NoError(t, err)

	fetchedProduct, err := repo.GetProductsWithStockByID(ctx, int(product.ID))
	require.NoError(t, err)
	require.Equal(t, 7, fetchedProduct.Quantity)

	fetchedOrder, err := repo.GetOrder(ctx, int(placedOrder.ID))
	require.NoError(t, err)
	require.Equal(t, uint64(135000), fetchedOrder.TotalKobo)
	require.Len(t, fetchedOrder.Items, 1)
	require.Equal(t, uint64(45000), fetchedOrder.Items[0].UnitPriceKobo)

	_, err = pool.Exec(ctx, "UPDATE products SET price_kobo = 99000 WHERE id = $1", product.ID)
	require.NoError(t, err)

	fetchedOrderAfterPriceChange, err := repo.GetOrder(ctx, int(placedOrder.ID))
	require.NoError(t, err)
	require.Equal(t, uint64(45000), fetchedOrderAfterPriceChange.Items[0].UnitPriceKobo)

	err = repo.WithTx(ctx, func(tx pgx.Tx) error {
		_, txErr := repo.DecrementInventory(ctx, tx, product.ID, 20)
		return txErr
	})
	require.ErrorIs(t, err, apperror.ErrInsufficientStock)

	fetchedAfterFailedTx, err := repo.GetProductsWithStockByID(ctx, int(product.ID))
	require.NoError(t, err)
	require.Equal(t, 7, fetchedAfterFailedTx.Quantity)
}
