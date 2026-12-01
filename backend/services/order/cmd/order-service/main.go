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
	"nopaynogain/backend/services/order/internal/order"
)

func main() {
	for _, key := range []string{"ORDER_DB_DB", "ORDER_DB_USER", "ORDER_DB_PASSWORD", "PRODUCT_GRPC_ADDRESS"} {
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
	conn, err := grpc.NewClient(os.Getenv("PRODUCT_GRPC_ADDRESS"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("configure product connection: %v", err)
	}
	defer conn.Close()
	grpcListener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen for gRPC: %v", err)
	}
	grpcServer := grpc.NewServer()
	order.RegisterGRPC(grpcServer, pool)
	go func() {
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()
	srv := &http.Server{Addr: ":8080", Handler: order.NewHandler(order.NewRepository(pool), order.NewGRPCProductClient(conn))}
	log.Printf("order service listening on %s", srv.Addr)
	if err = srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
func databaseURL() string {
	host, port := os.Getenv("ORDER_DB_HOST"), os.Getenv("ORDER_DB_PORT")
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	u := url.URL{Scheme: "postgres", User: url.UserPassword(os.Getenv("ORDER_DB_USER"), os.Getenv("ORDER_DB_PASSWORD")), Host: net.JoinHostPort(host, port), Path: "/" + os.Getenv("ORDER_DB_DB")}
	return u.String()
}
