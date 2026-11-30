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
