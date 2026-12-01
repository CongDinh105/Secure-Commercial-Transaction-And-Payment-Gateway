package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"nopaynogain/backend/services/payment/internal/payment"
)

func main() {
	for _, key := range []string{"PAYMENT_DB_DB", "PAYMENT_DB_USER", "PAYMENT_DB_PASSWORD", "STRIPE_SECRET_KEY", "STRIPE_WEBHOOK_SECRET", "ORDER_GRPC_ADDRESS"} {
		if os.Getenv(key) == "" {
			log.Fatalf("required environment variable %s is not set", key)
		}
	}
	pool, err := pgxpool.New(context.Background(), databaseURL())
	if err != nil {
		log.Fatalf("configure database: %v", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = pool.Ping(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	conn, err := grpc.NewClient(os.Getenv("ORDER_GRPC_ADDRESS"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("configure order connection: %v", err)
	}
	defer conn.Close()
	srv := &http.Server{Addr: ":8080", Handler: payment.NewHandler(pool, conn, os.Getenv("STRIPE_SECRET_KEY"), os.Getenv("STRIPE_WEBHOOK_SECRET"))}
	log.Printf("payment service listening on %s", srv.Addr)
	if err = srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
func databaseURL() string {
	host, port := os.Getenv("PAYMENT_DB_HOST"), os.Getenv("PAYMENT_DB_PORT")
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	u := url.URL{Scheme: "postgres", User: url.UserPassword(os.Getenv("PAYMENT_DB_USER"), os.Getenv("PAYMENT_DB_PASSWORD")), Host: net.JoinHostPort(host, port), Path: "/" + os.Getenv("PAYMENT_DB_DB")}
	return u.String()
}
