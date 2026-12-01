package payment

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(r.Header.Get("X-Auth-Subject")) == "" {
		writeError(w, 401, "authentication required")
		return
	}
	if r.Header.Get("X-Auth-Role") != "buyer" {
		writeError(w, 403, "buyer role required")
		return
	}
	var in struct {
		OrderID string `json:"order_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil || strings.TrimSpace(in.OrderID) == "" {
		writeError(w, 400, "order_id is required")
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) < 1 || len(key) > 255 {
		writeError(w, 400, "Idempotency-Key header is required (max 255 characters)")
		return
	}
	o, err := h.orders.get(r.Context(), in.OrderID)
	if err != nil {
		writeError(w, 404, "order not found")
		return
	}
	if o.Status != "pending" || o.Amount <= 0 || o.Currency == "" {
		writeError(w, 409, "order is not payable")
		return
	}
	if o.UserID != strings.TrimSpace(r.Header.Get("X-Auth-Subject")) {
		writeError(w, 403, "order may only be paid by its owner")
		return
	}
	var status, session, checkoutURL, transactionOrder string
	err = h.db.QueryRow(r.Context(), `INSERT INTO transactions(order_id,idempotency_key,status,amount,currency) VALUES($1,$2,'pending',$3,$4) ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=EXCLUDED.idempotency_key RETURNING status,COALESCE(stripe_session_id,''),COALESCE(checkout_url,''),order_id::text`, o.ID, key, o.Amount, strings.ToLower(o.Currency)).Scan(&status, &session, &checkoutURL, &transactionOrder)
	if err != nil {
		writeError(w, 500, "could not create transaction")
		return
	}
	if transactionOrder != o.ID {
		writeError(w, 409, "idempotency key already used")
		return
	}
	if session != "" {
		writeJSON(w, 200, map[string]string{"session_id": session, "checkout_url": checkoutURL})
		return
	}
	if status != "pending" {
		writeError(w, 409, "idempotency key already used")
		return
	}
	form := url.Values{
		"mode":                {"payment"},
		"success_url":         {"http://localhost:3001/payment/success?session_id={CHECKOUT_SESSION_ID}"},
		"cancel_url":          {"http://localhost:3001/payment/cancel"},
		"client_reference_id": {o.ID}, "metadata[order_id]": {o.ID},
		"line_items[0][quantity]":                       {"1"},
		"line_items[0][price_data][currency]":           {strings.ToLower(o.Currency)},
		"line_items[0][price_data][unit_amount]":        {strconv.FormatInt(o.Amount, 10)},
		"line_items[0][price_data][product_data][name]": {"Order " + o.ID},
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		writeError(w, 500, "could not create checkout session")
		return
	}
	req.Header.Set("Authorization", "Bearer "+h.stripeKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", key)
	resp, err := h.client.Do(req)
	if err != nil {
		writeError(w, 502, "payment provider unavailable")
		return
	}
	defer resp.Body.Close()
	var result struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || json.NewDecoder(resp.Body).Decode(&result) != nil || result.ID == "" {
		writeError(w, 502, "payment provider rejected checkout")
		return
	}
	_, err = h.db.Exec(r.Context(), `UPDATE transactions SET stripe_session_id=$2,checkout_url=$3,updated_at=now() WHERE idempotency_key=$1`, key, result.ID, result.URL)
	if err != nil {
		writeError(w, 500, "could not save transaction")
		return
	}
	writeJSON(w, 201, map[string]string{"session_id": result.ID, "checkout_url": result.URL})
}
