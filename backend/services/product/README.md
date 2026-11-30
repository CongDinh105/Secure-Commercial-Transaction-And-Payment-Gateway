# Product service

The service listens on HTTP port 8080 and gRPC port 9090. Through the API gateway:

- `GET /api/products` publicly returns the product list.
- `POST /api/products` creates a product and requires a seller access token. JSON fields: `product_name`, `price`, optional `currency` (`VND`), and optional `stock` (defaults to zero).

The order service uses `product.v1.ProductService` gRPC methods to look up products and adjust stock atomically. Stock adjustments reject changes that would make stock negative.

Configure `PRODUCT_DB_DB`, `PRODUCT_DB_USER`, and `PRODUCT_DB_PASSWORD` in `backend/.env`. Compose initializes `product-db` from `migrations/001-init.sql` on first database startup.
