package product

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type Handler struct{ repo Repository }

func NewHandler(repo Repository) http.Handler {
	h := &Handler{repo: repo}
	m := http.NewServeMux()
	m.HandleFunc("GET /products", h.list)
	m.HandleFunc("POST /products", h.create)
	return m
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Auth-Role") != "seller" {
		writeError(w, http.StatusForbidden, "seller role required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in struct {
		ProductName string `json:"product_name"`
		Currency    string `json:"currency"`
		Price       int64  `json:"price"`
		Stock       int32  `json:"stock"`
	}
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
		writeError(w, 400, "invalid JSON request")
		return
	}
	in.ProductName = strings.TrimSpace(in.ProductName)
	if in.ProductName == "" || len(in.ProductName) > 200 || in.Price <= 0 || in.Stock < 0 || (in.Currency != "" && !strings.EqualFold(in.Currency, "VND")) {
		writeError(w, 400, "product_name, positive price, nonnegative stock, and VND currency are required")
		return
	}
	p, err := h.repo.Create(r.Context(), in.ProductName, in.Price, in.Stock)
	if err != nil {
		writeError(w, 400, "could not create product")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, 500, "could not list products")
		return
	}
	writeJSON(w, 200, items)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
