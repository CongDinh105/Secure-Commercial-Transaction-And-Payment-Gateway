# Payment service

The service listens on HTTP port 8080. `POST /api/payments/checkout` accepts
`{"order_id":"…"}` and requires an authenticated buyer plus an
`Idempotency-Key` header. It creates a Stripe Checkout session for the pending
order and returns its session ID and checkout URL. Stripe CLI forwards signed
checkout webhooks to `/api/payments/webhook`; successful payment events update
the transaction and then set the order to `paid` over gRPC.

Configure `PAYMENT_DB_DB`, `PAYMENT_DB_USER`, `PAYMENT_DB_PASSWORD`,
`STRIPE_SECRET_KEY`, and `STRIPE_WEBHOOK_SECRET` in `backend/.env`.
