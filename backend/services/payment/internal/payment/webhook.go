package payment

import (
	"encoding/json"
	"io"
	"net/http"
)

type stripeEvent struct {
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID                string            `json:"id"`
			ClientReferenceID string            `json:"client_reference_id"`
			PaymentStatus     string            `json:"payment_status"`
			Metadata          map[string]string `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || !verifySignature(body, r.Header.Get("Stripe-Signature"), h.webhookSecret) {
		writeError(w, 400, "invalid webhook signature")
		return
	}
	var event stripeEvent
	if json.Unmarshal(body, &event) != nil {
		writeError(w, 400, "invalid webhook event")
		return
	}
	obj := event.Data.Object
	orderID := obj.Metadata["order_id"]
	success := event.Type == "checkout.session.completed" || event.Type == "checkout.session.async_payment_succeeded"
	failed := event.Type == "checkout.session.expired" || event.Type == "checkout.session.async_payment_failed"
	if !success && !failed {
		w.WriteHeader(http.StatusOK)
		return
	}
	if orderID == "" {
		orderID = obj.ClientReferenceID
	}
	if orderID == "" {
		writeError(w, 400, "order_id missing")
		return
	}
	newStatus := "failed"
	if success {
		if event.Type == "checkout.session.completed" && obj.PaymentStatus != "paid" {
			w.WriteHeader(http.StatusOK)
			return
		}
		newStatus = "paid"
	}
	var actualOrderID string
	err = h.db.QueryRow(r.Context(), `UPDATE transactions SET status=$2,updated_at=now() WHERE stripe_session_id=$1 AND order_id::text=$3 AND status IN ('pending',$2) RETURNING order_id::text`, obj.ID, newStatus, orderID).Scan(&actualOrderID)
	if err != nil {
		writeError(w, 500, "transaction update failed")
		return
	}
	if success {
		if err = h.orders.paid(r.Context(), actualOrderID); err != nil {
			writeError(w, 502, "order status update failed")
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}
