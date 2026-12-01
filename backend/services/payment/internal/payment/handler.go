package payment

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type Handler struct {
	db                       *pgxpool.Pool
	orders                   orderClient
	stripeKey, webhookSecret string
	client                   *http.Client
}

func NewHandler(db *pgxpool.Pool, conn *grpc.ClientConn, stripeKey, webhookSecret string) http.Handler {
	h := &Handler{
		db: db, orders: orderClient{conn}, stripeKey: stripeKey,
		webhookSecret: webhookSecret, client: &http.Client{Timeout: 15 * time.Second},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /payments/checkout", h.checkout)
	mux.HandleFunc("POST /payments/webhook", h.webhook)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
