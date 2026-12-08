package handler_test

import (
	"bytes"
	"context"
	"e_comerce/internal/handler"
	"e_comerce/internal/repository"
	"e_comerce/internal/router"
	"e_comerce/internal/service"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

type callResult struct {
	status int
	body   []byte
	err    error
}

func SetupServeryTest(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()

	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("Note: .env not loaded, using system environment")
	}

	db := os.Getenv("DB_URL")
	if db == "" {
		t.Skip("DB_URL is not set")
	}

	jwt := os.Getenv("JWT_SECRET")
	if jwt == "" {
		t.Skip("JWT_SECRET is not set")
	}

	t.Setenv("DB_URL", db)
	t.Setenv("JWT_SECRET", jwt)

	pool, err := pgxpool.New(ctx, db)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	truncateAllTables(t, ctx, pool)

	repo := repository.New(pool)
	authSvc := service.NewAuthService(repo)
	orderSvc := service.NewOrderService(repo)
	productSvc := service.NewProductService(repo)

	h := handler.NewHandler(repo, authSvc, orderSvc, productSvc)

	mux := router.NewRouter(h).SetupRoutes()

	ts := httptest.NewServer(mux)

	t.Cleanup(func() { ts.Close(); pool.Close() })
	return ts, pool

}

func truncateAllTables(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	query := `
		TRUNCATE idempotency_keys, order_items, orders, inventory, products, users RESTART IDENTITY CASCADE
	`

	_, err := pool.Exec(ctx, query)
	if err != nil {
		t.Fatalf("Failed to truncate tables: %v", err)
	}

}

func doJSON(t *testing.T, method, url, token, idmpKey string, rawBody []byte) (status int, body []byte) {
	t.Helper()

	var bodyReader io.Reader
	if len(rawBody) > 0 {
		bodyReader = bytes.NewReader(rawBody)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, url, bodyReader)
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	if idmpKey != "" {
		req.Header.Set("Idempotency-Key", idmpKey)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, respBody

}

func doJSONNoFail(ctx context.Context, method, url, token, idempotencyKey string, rawBody []byte) (status int, body []byte, err error) {
	var bodyReader io.Reader
	if len(rawBody) > 0 {
		bodyReader = bytes.NewReader(rawBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return 0, nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}

	return resp.StatusCode, respBody, nil
}

func registerAndLogin(t *testing.T, ts *httptest.Server, email, role string) string {
	signupPayload, err := json.Marshal(map[string]string{
		"first_name": "John",
		"last_name":  "Doe",
		"email":      email,
		"role":       role,
		"password":   "password123",
	})

	status, body := doJSON(t, http.MethodPost, ts.URL+"/auth/register", "", "", signupPayload)
	require.Equal(t, http.StatusCreated, status, "register failed: %s", string(body))

	loginPayload, err := json.Marshal(map[string]string{
		"email":    email,
		"password": "password123",
	})
	require.NoError(t, err)

	status, body = doJSON(t, http.MethodPost, ts.URL+"/auth/login", "", "", loginPayload)
	require.Equal(t, http.StatusOK, status, "login failed: %s", string(body))

	var authResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &authResp))
	require.NotEmpty(t, authResp.Data.Token)

	return authResp.Data.Token

}

func createProduct(t *testing.T, ts *httptest.Server, token, sku string, priceKobo, qty int64) int64 {

	t.Helper()

	payload, err := json.Marshal(map[string]any{
		"sku":         sku,
		"name":        "Product " + sku,
		"description": "Description " + sku,
		"price_kobo":  priceKobo,
		"Quantity":    qty,
	})
	require.NoError(t, err)

	status, body := doJSON(t, http.MethodPost, ts.URL+"/products", token, "", payload)
	require.Equal(t, http.StatusCreated, status, "create product failed: %s", string(body))

	var createResp struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &createResp))
	require.NotZero(t, createResp.Data.ID)

	return createResp.Data.ID

}

func createOrder(t *testing.T, ts *httptest.Server, token, idmpKey string, reqBody []byte) int64 {

	t.Helper()

	status, body := doJSON(t, http.MethodPost, ts.URL+"/orders", token, idmpKey, reqBody)
	require.Equal(t, http.StatusCreated, status, "create order failed: %s", string(body))

	var createResp struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &createResp))
	require.NotZero(t, createResp.ID)

	return createResp.ID
}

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
	var createdCount, conflictCount int
	for i, res := range results {
		require.NoError(t, res.err, "request %d returned network error", i)

		switch res.status {
		case http.StatusCreated:
			createdCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Fatalf("unexpected status %d on request %d: %s", res.status, i, string(res.body))
		}
	}

	require.Equal(t, 1, createdCount, "expected exactly 1 order to succeed with 201; results: %+v", results)
	require.Equal(t, 1, conflictCount, "expected exactly 1 order to fail with 409; results: %+v", results)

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

func TestCreateOrder_Handler(t *testing.T) {
	ts, pool := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "admin@test.com", "admin")
	memberToken := registerAndLogin(t, ts, "member@test.com", "member")

	prdID := createProduct(t, ts, adminToken, "SKU-100", 15000, 5)

	cases := []struct {
		name       string
		idmpKey    string
		payload    map[string]any
		wantStatus int
	}{
		{
			name:    "happy path",
			idmpKey: "handler-happy-1",
			payload: map[string]any{
				"items": []map[string]any{
					{"product_id": prdID, "quantity": 2},
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:    "missing idempotency key",
			idmpKey: "",
			payload: map[string]any{
				"items": []map[string]any{
					{"product_id": prdID, "quantity": 1},
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "insufficient stock",
			idmpKey: "handler-insuff-1",
			payload: map[string]any{
				"items": []map[string]any{
					{"product_id": prdID, "quantity": 10},
				},
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:    "invalid quantity zero",
			idmpKey: "handler-zero-qty-1",
			payload: map[string]any{
				"items": []map[string]any{
					{"product_id": prdID, "quantity": 0},
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "invalid quantity negative",
			idmpKey: "handler-neg-qty-1",
			payload: map[string]any{
				"items": []map[string]any{
					{"product_id": prdID, "quantity": -3},
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "empty line items",
			idmpKey: "handler-empty-items-1",
			payload: map[string]any{
				"items": []map[string]any{},
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.payload)
			require.NoError(t, err)

			status, body := doJSON(t, http.MethodPost, ts.URL+"/orders", memberToken, tc.idmpKey, raw)
			require.Equal(t, tc.wantStatus, status, "body: %s", string(body))
		})
	}

	var remaining int
	err := pool.QueryRow(t.Context(), "SELECT quantity FROM inventory WHERE product_id = $1", prdID).Scan(&remaining)
	require.NoError(t, err)
	require.Equal(t, 3, remaining)

	var snapshotPrice int64
	err = pool.QueryRow(t.Context(), "SELECT unit_price_kobo FROM order_items WHERE product_id = $1", prdID).Scan(&snapshotPrice)
	require.NoError(t, err)
	require.Equal(t, int64(15000), snapshotPrice)
}

func TestCreateOrder_Idempotency(t *testing.T) {
	ts, pool := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "admin@test.com", "admin")
	memberToken := registerAndLogin(t, ts, "member@test.com", "member")

	prdID := createProduct(t, ts, adminToken, "SKU-200", 50000, 10)

	body1, err := json.Marshal(map[string]any{
		"items": []map[string]any{
			{"product_id": prdID, "quantity": 2},
		},
	})
	require.NoError(t, err)

	status1, resp1 := doJSON(t, http.MethodPost, ts.URL+"/orders", memberToken, "idem-key-1", body1)
	require.Equal(t, http.StatusCreated, status1, "body: %s", string(resp1))

	status2, resp2 := doJSON(t, http.MethodPost, ts.URL+"/orders", memberToken, "idem-key-1", body1)
	require.Equal(t, http.StatusCreated, status2, "body: %s", string(resp2))
	require.True(t, bytes.Equal(resp1, resp2), "replayed response must be byte-identical")

	bodyDifferent, err := json.Marshal(map[string]any{
		"items": []map[string]any{
			{"product_id": prdID, "quantity": 3},
		},
	})
	require.NoError(t, err)

	status3, resp3 := doJSON(t, http.MethodPost, ts.URL+"/orders", memberToken, "idem-key-1", bodyDifferent)
	require.Equal(t, http.StatusUnprocessableEntity, status3, "body: %s", string(resp3))

	var orderCount int
	err = pool.QueryRow(t.Context(), "SELECT COUNT(*) FROM orders").Scan(&orderCount)
	require.NoError(t, err)
	require.Equal(t, 1, orderCount)
}

func TestOrder_ForbiddenAccess(t *testing.T) {
	ts, _ := SetupServeryTest(t)

	adminToken := registerAndLogin(t, ts, "admin@test.com", "admin")
	member1Token := registerAndLogin(t, ts, "member1@test.com", "member")
	member2Token := registerAndLogin(t, ts, "member2@test.com", "member")

	prdID := createProduct(t, ts, adminToken, "SKU-300", 10000, 5)

	payload, err := json.Marshal(map[string]any{
		"items": []map[string]any{
			{"product_id": prdID, "quantity": 1},
		},
	})
	require.NoError(t, err)

	orderID := createOrder(t, ts, member1Token, "own-order-1", payload)

	orderURL := fmt.Sprintf("%s/orders/%d", ts.URL, orderID)

	status, body := doJSON(t, http.MethodGet, orderURL, member2Token, "", nil)
	require.Equal(t, http.StatusForbidden, status, "body: %s", string(body))

	status, body = doJSON(t, http.MethodGet, orderURL, adminToken, "", nil)
	require.Equal(t, http.StatusOK, status, "body: %s", string(body))
}
