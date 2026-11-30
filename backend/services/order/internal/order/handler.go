package order

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type Handler struct {
	repo     *Repository
	products ProductClient
}

func NewHandler(repo *Repository, products ProductClient) http.Handler {
	h := &Handler{repo: repo, products: products}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("PATCH /orders/{id}/status", h.cancel)
	return mux
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Auth-Role") != "buyer" {
		writeError(w, 403, "buyer role required")
		return
	}
	userID := strings.TrimSpace(r.Header.Get("X-Auth-Subject"))
	if userID == "" {
		writeError(w, 401, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in struct {
		Items []ItemInput `json:"items"`
	}
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
		writeError(w, 400, "invalid JSON request")
		return
	}
	o, err := h.repo.Create(r.Context(), userID, in.Items, h.products)
	if err != nil {
		writeError(w, 400, "could not create order")
		return
	}
	writeJSON(w, 201, o)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	subject := strings.TrimSpace(r.Header.Get("X-Auth-Subject"))
	if subject == "" {
		writeError(w, 401, "authentication required")
		return
	}
	if userID == "" {
		userID = subject
	}
	if userID != subject {
		writeError(w, 403, "orders may only be read by their owner")
		return
	}
	orders, err := h.repo.List(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "could not list orders")
		return
	}
	writeJSON(w, 200, orders)
}
func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Auth-Role") != "buyer" {
		writeError(w, 403, "buyer role required")
		return
	}
	userID := strings.TrimSpace(r.Header.Get("X-Auth-Subject"))
	var in struct {
		Status string `json:"status"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF || in.Status != "cancelled" {
		writeError(w, 400, "status must be cancelled")
		return
	}
	o, err := h.repo.Cancel(r.Context(), r.PathValue("id"), userID, h.products)
	if errors.Is(err, ErrNotFound) {
		writeError(w, 404, "order not found")
		return
	}
	if err != nil {
		writeError(w, 409, "could not cancel order")
		return
	}
	writeJSON(w, 200, o)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
