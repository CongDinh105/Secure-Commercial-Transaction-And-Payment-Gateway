# Order service

The service listens on HTTP port 8080 and calls the Product service over gRPC.

- `POST /api/orders` requires a buyer access token and JSON `{ "items": [{ "product_id": "…", "quantity": 1 }] }`.
- `GET /api/orders?user_id=…` returns orders for the authenticated user. The requested ID must match the token subject; omitting it uses the authenticated user.
- `PATCH /api/orders/{id}/status` accepts `{ "status": "cancelled" }` for the buyer's own order. A pending order reserves stock; cancellation restores it once.

Each order stores a product name and unit-price snapshot, quantity, VND total, owner, status, and timestamps. Configure `ORDER_DB_DB`, `ORDER_DB_USER`, and `ORDER_DB_PASSWORD` in `backend/.env`. Compose initializes `order-db` from `migrations/001-init.sql` on first database startup.
