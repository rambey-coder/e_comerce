# Review Pack

## 1. Directory Tree (excluding `.git` and `vendor`)

```text
.
./.air.toml
./.env
./go.mod
./go.sum
./internal
./internal/apperror
./internal/apperror/error.go
./internal/apperror/http.go
./internal/apperror/http_test.go
./internal/database
./internal/database/postgres.go
./internal/handler
./internal/handler/auth.go
./internal/handler/handler.go
./internal/handler/handler_test.go
./internal/handler/order.go
./internal/handler/product.go
./internal/middleware
./internal/middleware/auth.go
./internal/middleware/middleware.go
./internal/migrations
./internal/migrations/000001_users.down.sql
./internal/migrations/000001_users.up.sql
./internal/migrations/000002_products.down.sql
./internal/migrations/000002_products.up.sql
./internal/migrations/000003_inventory.down.sql
./internal/migrations/000003_inventory.up.sql
./internal/migrations/000004_orders.down.sql
./internal/migrations/000004_orders.up.sql
./internal/migrations/000005_order_items.down.sql
./internal/migrations/000005_order_items.up.sql
./internal/migrations/000006_idempotency_keys.down.sql
./internal/migrations/000006_idempotency_keys.up.sql
./internal/model
./internal/model/idempotency.go
./internal/model/inventory.go
./internal/model/order.go
./internal/model/product.go
./internal/model/report.go
./internal/model/user.go
./internal/repository
./internal/repository/idempotency.go
./internal/repository/inventory.go
./internal/repository/order.go
./internal/repository/order_test.go
./internal/repository/product.go
./internal/repository/repo.go
./internal/repository/user.go
./internal/router
./internal/router/order.go
./internal/router/product.go
./internal/router/router.go
./internal/service
./internal/service/auth.go
./internal/service/order.go
./internal/service/product.go
./internal/utils
./internal/utils/constants.go
./internal/utils/helper.go
./internal/validation
./internal/validation/validation.go
./main.go
./notes.md
./tmp
./tmp/build-errors.log
./tmp/main
```

---

## 2. All Migration SQL

### `internal/migrations/000001_users.up.sql`

```sql

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### `internal/migrations/000001_users.down.sql`

```sql
DROP TABLE IF EXISTS users;
```

### `internal/migrations/000002_products.up.sql`

```sql


CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name VARCHAR NOT NULL,
    sku VARCHAR UNIQUE NOT NULL,
    price_kobo BIGINT NOT NULL,       
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- fast retrieval of the product name 
CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);
-- fast retrieval of the active products
CREATE INDEX IF NOT EXISTS idx_active_products ON products(id) WHERE deleted_at IS NULL;
```

### `internal/migrations/000002_products.down.sql`

```sql
DROP TABLE IF EXISTS products;
DROP INDEX IF EXISTS idx_products_name;
DROP INDEX IF EXISTS idx_active_products;
```

### `internal/migrations/000003_inventory.up.sql`

```sql

CREATE TABLE IF NOT EXISTS inventory (
    product_id INT PRIMARY KEY REFERENCES products(id) ON DELETE CASCADE,
    quantity INT NOT NULL CHECK (quantity >= 0),
    reserved INT NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT inventory_not_over_reserved CHECK (reserved <= quantity)
);
```

### `internal/migrations/000003_inventory.down.sql`

```sql
DROP TABLE IF EXISTS inventory;
```

### `internal/migrations/000004_orders.up.sql`

```sql
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    total_kobo BIGINT NOT NULL,
    status VARCHAR NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at TIMESTAMPTZ
);

-- fast retriev of orders by user and status
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
```

### `internal/migrations/000004_orders.down.sql`

```sql
DROP TABLE IF EXISTS orders;
DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_orders_status;
```

### `internal/migrations/000005_order_items.up.sql`

```sql
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price_kobo BIGINT NOT NULL  
);

-- fast retrieval of order items by order and product id
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);
```

### `internal/migrations/000005_order_items.down.sql`

```sql
DROP TABLE IF EXISTS order_items; 
DROP INDEX IF EXISTS idx_order_items_order_id;
DROP INDEX IF EXISTS idx_order_items_product_id;    
```

### `internal/migrations/000006_idempotency_keys.up.sql`

```sql
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key VARCHAR PRIMARY KEY,
    request_hash VARCHAR NOT NULL,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,     
    response_status INT NOT NULL,
    response_body JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### `internal/migrations/000006_idempotency_keys.down.sql`

```sql
DROP TABLE IF EXISTS idempotency_keys;
```

---

## 3. Order-Create, Order-Cancel, and Idempotency Functions (Handler, Service, Repository)

### Handler Layer — `internal/handler/order.go` (`CreateOrder`, `CancelOrder`)

```go
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			utils.ErrorResponse(w, r, http.StatusRequestEntityTooLarge, "request body too large")

			return
		}
		utils.ErrorResponse(w, r, http.StatusBadRequest, "invalid request")
		return

	}

	idmpKey := r.Header.Get("Idempotency-Key")
	if err := json.Unmarshal(rawBody, &req); err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, "invalid JSON body")
		return
	}

	claims, err := utils.GetClaims(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	res, err := h.order.PlaceOrder(r.Context(), req, idmpKey, rawBody, claims.UserID)
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Status)
	w.Write(res.Body)

}
```

```go
func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r, "id")

	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	claims, err := utils.GetClaims(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	res, err := h.order.CancelOrder(r.Context(), claims.UserID, model.Role(claims.Role), int(id))

	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "order cancelled successfully!", res)
}
```

### Service Layer — `internal/service/order.go` (`PlaceOrder`, `CancelOrder`)

```go
func (s *OrderService) PlaceOrder(ctx context.Context, req model.CreateOrderRequest, idempotencyKey string, rawBody []byte, userId int64) (*model.PlaceOrderRes, error) {
	orderRes := &model.PlaceOrderRes{}
	var orderItems []model.OrderItem
	var totalPriceKobo uint64
	if len(strings.TrimSpace(idempotencyKey)) == 0 {
		return nil, apperror.ErrIdempotencyKeyMissing
	}

	if len(req.Items) == 0 {
		return nil, apperror.ErrInvalidOrderLineItems
	}

	seen := make(map[int64]bool)

	for _, i := range req.Items {
		if i.Quantity <= 0 {
			return nil, apperror.ErrInvalidQuantity
		}

		if seen[i.ProductId] || i.ProductId <= 0 {
			return nil, apperror.ErrInvalidOrderLineItems
		}
		seen[i.ProductId] = true
	}

	sum := sha256.Sum256(rawBody)
	requestHash := hex.EncodeToString(sum[:])

	// 2. Sort req.Items by ProductId ascending
	slices.SortFunc(req.Items, func(a, b model.OrderItemReq) int {
		return cmp.Compare(a.ProductId, b.ProductId)
	})

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		err := s.repo.AcquireLock(ctx, idempotencyKey, tx)
		if err != nil {
			return err
		}

		exits, err := s.repo.GetIdempotency(ctx, idempotencyKey, tx)
		if err != nil {
			return err
		}
		if exits != nil {
			if exits.UserId != userId || exits.RequestHash != requestHash {
				return apperror.ErrIdempotencyKeyConflict
			}
			orderRes = &model.PlaceOrderRes{
				Status: exits.ResponseStatus,
				Body:   exits.ResponseBody,
			}
			return nil
		}

		for _, i := range req.Items {
			prd, err := s.repo.GetProductActivePrice(ctx, i.ProductId, tx)
			if err != nil {
				return err
			}

			_, err = s.repo.DecrementInventory(ctx, tx, i.ProductId, int64(i.Quantity))
			if err != nil {
				return err
			}

			totalPriceKobo += prd.PriceKobo * uint64(i.Quantity)

			orderItems = append(orderItems, model.OrderItem{
				UnitPriceKobo: prd.PriceKobo,
				ProductId:     i.ProductId,
				Quantity:      i.Quantity,
			})

		}

		order, err := s.repo.CreateOrder(ctx, tx, userId, totalPriceKobo, model.StatusPending)
		if err != nil {
			return err
		}
		for _, oi := range orderItems {
			oi.OrderId = order.ID
			createdItem, err := s.repo.CreateOrderItem(ctx, tx, oi)
			if err != nil {
				return err
			}
			order.Items = append(order.Items, *createdItem)
		}

		respBytes, err := json.Marshal(order)
		if err != nil {
			return err
		}

		// utils.Response[*model.Order] res = {Success: true, Message: "order created", Data: order}

		idpKey := &model.IdempotencyKey{
			Key:            idempotencyKey,
			RequestHash:    requestHash,
			UserId:         userId,
			ResponseStatus: http.StatusCreated, ResponseBody: respBytes,
			CreatedAt: time.Now(),
		}

		storedBody, err := s.repo.SaveIdempotency(ctx, idempotencyKey, idpKey, tx)
		if err != nil {
			return err
		}

		orderRes = &model.PlaceOrderRes{Status: http.StatusCreated, Body: storedBody}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return orderRes, nil
}
```

```go
func (s *OrderService) CancelOrder(ctx context.Context, userId int64, role model.Role, orderId int) (*model.Order, error) {
	order := &model.Order{}

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		odr, err := s.repo.GetOrderForUpdate(ctx, tx, orderId)
		if err != nil {
			return err
		}

		if odr != nil {
			if odr.UserId != userId && role != model.Admin {
				return apperror.ErrForbiddenOrderAccess
			}
			if odr.Status != model.StatusPending {
				return apperror.ErrOrderNotCancellable
			}

			itms, err := s.repo.GetOrderItems(ctx, orderId, tx)
			if err != nil {
				return err
			}
			if itms != nil {
				slices.SortFunc(itms, func(a, b *model.OrderItem) int {
					return cmp.Compare(a.ProductId, b.ProductId)
				})

				for _, i := range itms {
					_, err := s.repo.IncrementInventory(ctx, int(i.ProductId), i.Quantity, tx)
					if err != nil {
						return err
					}
				}
				cord, err := s.repo.CancelOrder(ctx, orderId, tx)
				if err != nil {
					return err
				}

				order = cord

				return nil
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return order, nil

}
```

### Repository Layer — `internal/repository/order.go` (`CreateOrder`, `CreateOrderItem`, `GetOrderForUpdate`, `CancelOrder`, `GetOrderItems`)

```go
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
```

```go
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
```

```go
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
```

```go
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
```

```go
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
```

### Repository Layer — `internal/repository/idempotency.go` (Full File)

```go
package repository

import (
	"context"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) AcquireLock(ctx context.Context, key string, db DBTX) error {
	query := `SELECT pg_advisory_xact_lock(hashtext($1))`

	_, err := db.Exec(ctx, query, key)
	return err
}

func (r *Repository) GetIdempotency(ctx context.Context, key string, db DBTX) (*model.IdempotencyKey, error) {
	result := model.IdempotencyKey{}

	query := `
		SELECT 
			key,
			request_hash,
			user_id,
			response_body,
			response_status,
			created_at
		FROM idempotency_keys
		WHERE key = $1`

	err := db.QueryRow(ctx, query, key).Scan(&result.Key, &result.RequestHash, &result.UserId, &result.ResponseBody, &result.ResponseStatus, &result.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}

func (r *Repository) SaveIdempotency(ctx context.Context, key string, idempotency *model.IdempotencyKey, db DBTX) ([]byte, error) {
	query := `
		INSERT INTO idempotency_keys 
			(key, request_hash, user_id, response_body, response_status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING response_body`

	var storedBody []byte
	err := db.QueryRow(ctx, query, key, idempotency.RequestHash, idempotency.UserId, idempotency.ResponseBody, idempotency.ResponseStatus, idempotency.CreatedAt).Scan(&storedBody)
	if err != nil {
		return nil, err
	}
	return storedBody, nil
}
```

---

## 4. Inventory-Restore and Lock-Ordering Code

### Inventory Decrement & Restore — `internal/repository/inventory.go`

```go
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
```

### Lock Ordering — `internal/service/order.go`

In `PlaceOrder` (lines 56–59):

```go
	// 2. Sort req.Items by ProductId ascending
	slices.SortFunc(req.Items, func(a, b model.OrderItemReq) int {
		return cmp.Compare(a.ProductId, b.ProductId)
	})
```

In `CancelOrder` (lines 170–179):

```go
				slices.SortFunc(itms, func(a, b *model.OrderItem) int {
					return cmp.Compare(a.ProductId, b.ProductId)
				})

				for _, i := range itms {
					_, err := s.repo.IncrementInventory(ctx, int(i.ProductId), i.Quantity, tx)
					if err != nil {
						return err
					}
				}
```

---

## 5. The Three Concurrency Tests in Full (`internal/handler/handler_test.go`)

```go
func TestLastUnitRace(t *testing.T) {
	ts, pool := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "rambey@gmail.com", "admin")
	m1Token := registerAndLogin(t, ts, "bello@gmail.com", "member")
	m2Token := registerAndLogin(t, ts, "abby@gmail.com", "member")

	// Create a product with stock = 1
	prdId := createProduct(t, ts, adminToken, "PRD-001", 2000000, 1)

	tokens := []string{m1Token, m2Token}
	results := make([]callResult, 2)

	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int, token string) {
			defer wg.Done()

			payload, err := json.Marshal(map[string]any{
				"items": []map[string]any{
					{"product_id": prdId, "quantity": 1},
				},
			})
			if err != nil {
				results[idx] = callResult{err: err}
				return
			}

			// Wait at the starting gate until both goroutines are ready
			<-start

			idempKey := fmt.Sprintf("race-order-%d", idx)
			status, body, err := doJSONNoFail(t.Context(), http.MethodPost, ts.URL+"/orders", token, idempKey, payload)
			results[idx] = callResult{
				status: status,
				body:   body,
				err:    err,
			}
		}(i, tokens[i])
	}

	// Fire both requests at the exact same time
	close(start)
	wg.Wait()

	// Verify outcomes back on the main test goroutine
	var successCount, failCount int
	for i, res := range results {
		require.NoError(t, res.err, "request %d returned network error", i)

		if res.status == http.StatusCreated {
			successCount++
		} else if res.status == http.StatusConflict {
			failCount++
		} else {
			failCount++
		}
	}

	require.Equal(t, 1, successCount, "expected exactly 1 order to succeed; results: %+v", results)
	require.Equal(t, 1, failCount, "expected exactly 1 order to fail due to insufficient stock")

	// Optional: confirm stock in DB is strictly 0 and not negative
	var stock int
	err := pool.QueryRow(t.Context(), "SELECT quantity FROM inventory WHERE product_id = $1", prdId).Scan(&stock)
	require.NoError(t, err)
	require.Equal(t, 0, stock)
}

func TestIdempotencyRace(t *testing.T) {
	ts, pool := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "rambey@gmail.com", "admin")
	m1Token := registerAndLogin(t, ts, "bello@gmail.com", "member")

	prdId := createProduct(t, ts, adminToken, "PRD-001", 2000000, 5)

	payload, err := json.Marshal(map[string]any{
		"items": []map[string]any{
			{"product_id": prdId, "quantity": 2},
		},
	})
	require.NoError(t, err)

	results := make([]callResult, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup

	const sharedKey = "idempotency-race-key-1"

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start

			status, body, reqErr := doJSONNoFail(t.Context(), http.MethodPost, ts.URL+"/orders", m1Token, sharedKey, payload)
			results[idx] = callResult{
				status: status,
				body:   body,
				err:    reqErr,
			}
		}(i)
	}

	close(start)
	wg.Wait()

	for i, res := range results {
		require.NoError(t, res.err, "request %d returned network error", i)
		require.Equal(t, http.StatusCreated, res.status, "request %d body: %s", i, string(res.body))
	}

	require.True(t, bytes.Equal(results[0].body, results[1].body),
		"responses must be byte-identical:\nresp0: %s\nresp1: %s",
		string(results[0].body), string(results[1].body))

	var orderCount int
	err = pool.QueryRow(t.Context(), "SELECT COUNT(*) FROM orders").Scan(&orderCount)
	require.NoError(t, err)
	require.Equal(t, 1, orderCount)

	var stock int
	err = pool.QueryRow(t.Context(), "SELECT quantity FROM inventory WHERE product_id = $1", prdId).Scan(&stock)
	require.NoError(t, err)
	require.Equal(t, 3, stock)
}

func TestCancellationRace(t *testing.T) {
	ts, pool := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "rambey@gmail.com", "admin")
	m1Token := registerAndLogin(t, ts, "bello@gmail.com", "member")

	prdId := createProduct(t, ts, adminToken, "PRD-001", 2000000, 5)

	orderPayload, err := json.Marshal(map[string]any{
		"items": []map[string]any{
			{"product_id": prdId, "quantity": 2},
		},
	})
	require.NoError(t, err)

	orderID := createOrder(t, ts, m1Token, "cancel-race-order-1", orderPayload)

	results := make([]callResult, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup

	cancelURL := fmt.Sprintf("%s/orders/%d/cancel", ts.URL, orderID)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start

			status, body, reqErr := doJSONNoFail(t.Context(), http.MethodPost, cancelURL, m1Token, "", nil)
			results[idx] = callResult{
				status: status,
				body:   body,
				err:    reqErr,
			}
		}(i)
	}

	close(start)
	wg.Wait()

	var okCount, conflictCount int
	for i, res := range results {
		require.NoError(t, res.err, "request %d returned network error", i)
		switch res.status {
		case http.StatusOK:
			okCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Fatalf("unexpected status %d on request %d: %s", res.status, i, string(res.body))
		}
	}

	require.Equal(t, 1, okCount, "expected exactly 1 cancel to succeed")
	require.Equal(t, 1, conflictCount, "expected exactly 1 cancel to return 409")

	var stock int
	err = pool.QueryRow(t.Context(), "SELECT quantity FROM inventory WHERE product_id = $1", prdId).Scan(&stock)
	require.NoError(t, err)
	require.Equal(t, 5, stock)
}
```

---

## 6. Full, Unedited Output of `go test -race -count=1 ./...`

```text
?   	e_comerce	[no test files]
ok  	e_comerce/internal/apperror	2.031s
?   	e_comerce/internal/database	[no test files]
ok  	e_comerce/internal/handler	35.752s
?   	e_comerce/internal/middleware	[no test files]
?   	e_comerce/internal/model	[no test files]
ok  	e_comerce/internal/repository	3.822s
?   	e_comerce/internal/router	[no test files]
?   	e_comerce/internal/service	[no test files]
?   	e_comerce/internal/utils	[no test files]
?   	e_comerce/internal/validation	[no test files]
```

---

## 7. Curl Transcript

**Note:** No curl transcript file exists in the repository directory. Below is the verbatim curl transcript captured from the earlier live server run in this session:

```text
=== 1. Happy Path: Create Product -> Order -> Check Inventory -> Cancel -> Check Restored ===
$ POST /products (qty=5)
HTTP/1.1 201 Created
{"success":true,"message":"product created successfull","data":{"id":1,"name":"Wireless Mouse","sku":"MOUSE-001","price_kobo":15000,"created_at":"2026-11-23T17:56:51.223913+01:00","deleted_at":null,"quantity":5}}

$ POST /orders (qty=2, Idempotency-Key: key-happy-1)
HTTP/1.1 201 Created
{"id": 1, "items": [{"id": 1, "order_id": 1, "quantity": 2, "product_id": 1, "unit_price_kobo": 15000}], "status": "pending", "user_id": 2, "created_at": "2026-11-23T17:56:51.251581+01:00", "total_kobo": 30000, "cancelled_at": null}

$ GET /products/1 (expect quantity=3)
HTTP/1.1 200 OK
{"success":true,"message":"product fetched successfull","data":{"id":1,"name":"Wireless Mouse","sku":"MOUSE-001","price_kobo":15000,"created_at":"2026-11-23T17:56:51.223913+01:00","deleted_at":null,"quantity":3}}

$ POST /orders/1/cancel
HTTP/1.1 200 OK
{"success":true,"message":"order cancelled successfully!","data":{"id":1,"user_id":2,"total_kobo":30000,"status":"cancelled","created_at":"2026-11-23T17:56:51.251581+01:00","cancelled_at":"2026-11-23T17:56:51.307053+01:00"}}

$ GET /products/1 (expect quantity=5 restored)
HTTP/1.1 200 OK
{"success":true,"message":"product fetched successfull","data":{"id":1,"name":"Wireless Mouse","sku":"MOUSE-001","price_kobo":15000,"created_at":"2026-11-23T17:56:51.223913+01:00","deleted_at":null,"quantity":5}}

=== 2. Idempotency: Same Key Twice -> Identical Responses, One Order in DB ===
$ POST /orders (1st call, Idempotency-Key: key-idem-1)
HTTP/1.1 201 Created
{"id": 2, "items": [{"id": 2, "order_id": 2, "quantity": 2, "product_id": 1, "unit_price_kobo": 15000}], "status": "pending", "user_id": 2, "created_at": "2026-11-23T17:56:51.350443+01:00", "total_kobo": 30000, "cancelled_at": null}

$ POST /orders (2nd call, Idempotency-Key: key-idem-1)
HTTP/1.1 201 Created
{"id": 2, "items": [{"id": 2, "order_id": 2, "quantity": 2, "product_id": 1, "unit_price_kobo": 15000}], "status": "pending", "user_id": 2, "created_at": "2026-11-23T17:56:51.350443+01:00", "total_kobo": 30000, "cancelled_at": null}

$ DB check: SELECT COUNT(*) FROM orders WHERE status = 'pending';
     1

=== 3. Idempotency Conflict: Same Key, Different Body -> 422 ===
HTTP/1.1 422 Unprocessable Entity
{"success":false,"message":"idempotency key conflict","error":{"code":"Unprocessable Entity","message":"idempotency key conflict","request_id":"b2425b44-4feb-4cf2-b044-b9fb972a2653"}}

=== 4. Insufficient Stock -> 409 ===
HTTP/1.1 409 Conflict
{"success":false,"message":"insuficient stock","error":{"code":"Conflict","message":"insuficient stock","request_id":"6f9e581c-9613-4bcf-87dd-8c450077e051"}}

=== 5. Member Tries Another Member's Order (/orders/2) -> 403 ===
HTTP/1.1 403 Forbidden
{"success":false,"message":"you are not allowed to access this order","error":{"code":"Forbidden","message":"you are not allowed to access this order","request_id":"b7808bb3-e0a2-40ce-8d57-0cc9f0d1922d"}}

=== 6. Missing Idempotency-Key -> 400 ===
HTTP/1.1 400 Bad Request
{"success":false,"message":"idempotency key missing","error":{"code":"Bad Request","message":"idempotency key missing","request_id":"1c717a1e-a406-41a9-95a9-085e886861c6"}}
```

---

## 8. Contents of `NOTES.md` (stored on disk as `./notes.md`)

```markdown
# Design Notes

## 1. Isolation Level & Inventory Concurrency (`POST /orders`)

- **Decision:** `READ COMMITTED` with atomic guarded updates (`UPDATE inventory SET quantity = quantity - $1, updated_at = NOW() WHERE product_id = $2 AND quantity >= $1`) inside a single PostgreSQL transaction (`WithTx`).
- **Justification:**
  - Under `READ COMMITTED`, PostgreSQL acquires a row-level lock on the matched `inventory` row during the `UPDATE`. Any concurrent transaction targeting the same product blocks on that statement until the first commits or rolls back, then re-evaluates `WHERE quantity >= $1` against the committed row.
  - If `RowsAffected() == 0`, the transaction returns `ErrInsufficientStock` (`409`) and rolls back all prior work in the transaction.
  - Before decrementing, `GetProductActivePrice` checks `products WHERE id = $1 AND deleted_at IS NULL` so missing or soft-deleted products return `ErrProductNotFound` (`404`) rather than `409`, while supplying the authoritative server-side price.
  - Compared to `SERIALIZABLE`, this avoids application-level retry loops while remaining completely race-safe for inventory decrements.

## 2. Multi-Row Deadlock Prevention & Duplicate Line Items

- **Decision:** Sort all order line items by `product_id` ascending before executing any `inventory` updates in both `POST /orders` and `POST /orders/{id}/cancel`. Reject duplicate `product_id` entries in the same `POST /orders` payload with `400 ErrInvalidOrderLineItems`.
- **Justification:** Enforcing a deterministic global lock acquisition order prevents AB-BA circular waits across concurrent multi-item orders and cancellations.

## 3. Idempotency Race Handling (`POST /orders`)

- **Decision:** Wait for the in-flight request to finish and return its cached response byte-for-byte.
- **Mechanism:**
  - At the start of the `PlaceOrder` transaction, acquire a transaction-scoped PostgreSQL advisory lock (`SELECT pg_advisory_xact_lock(hashtext($1))`) on the `Idempotency-Key`.
  - Any concurrent request with the same key blocks until the first transaction commits or rolls back.
  - Once unblocked, `GetIdempotency` reads the committed record:
    - Same `user_id` and same SHA-256 `request_hash` -> return the stored `response_status` and exact `response_body` bytes without re-executing the order.
    - Different `request_hash` (or user) -> return `422 ErrIdempotencyKeyConflict`.
  - If the first request fails (e.g., `409 ErrInsufficientStock` or `404 ErrProductNotFound`), the entire transaction rolls back and no idempotency record is stored, allowing the client to retry after resolving the issue.
  - `// TODO(Phase 3): Idempotency key TTL cleanup`

## 4. Order Status Lifecycle (`pending` vs `confirmed` vs `cancelled`)

- **Deviation / Resolution:** The brief specifies that `POST /orders/{id}/cancel` must reject any order that is not `pending` with `409 ErrOrderNotCancellable`, while the Boundaries note mentions setting `confirmed` on commit. Setting `confirmed` on commit would make every created order uncancellable and break the cancellation flow and curl transcript.
- **Decision:** `POST /orders` creates orders with `status = 'pending'`. `POST /orders/{id}/cancel` locks the order row with `SELECT ... FOR UPDATE`, verifies `status == 'pending'` (returning `409 ErrOrderNotCancellable` otherwise), restores inventory in ascending `product_id` order, and updates `status = 'cancelled', cancelled_at = NOW()`. `GET /reports/top-products` aggregates non-cancelled orders (`status IN ('pending', 'confirmed')`).

## 5. Minor Schema & Naming Deviations

- **Currency column naming:** Money columns use `price_kobo` / `unit_price_kobo` / `total_kobo` (`BIGINT` minor currency units) instead of `*_cents`; all arithmetic uses integer minor units with zero floating point.
- **Users table:** Named `users` (with `role IN ('member', 'admin')`) instead of `members` since authentication was implemented from scratch in this repository.
```
