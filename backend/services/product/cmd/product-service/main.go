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
	"nopaynogain/backend/services/product/internal/product"
)

func main() {
	for _, key := range []string{"PRODUCT_DB_DB", "PRODUCT_DB_USER", "PRODUCT_DB_PASSWORD"} {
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
	repo := product.NewPostgresRepository(pool)
	grpcListener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen for gRPC: %v", err)
	}
	grpcServer := grpc.NewServer()
	product.RegisterGRPC(grpcServer, repo)
	go func() {
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()
	srv := &http.Server{Addr: ":8080", Handler: product.NewHandler(repo)}
	log.Printf("product service listening on %s", srv.Addr)
	if err = srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func databaseURL() string {
	host, port := os.Getenv("PRODUCT_DB_HOST"), os.Getenv("PRODUCT_DB_PORT")
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}
	u := url.URL{Scheme: "postgres", User: url.UserPassword(os.Getenv("PRODUCT_DB_USER"), os.Getenv("PRODUCT_DB_PASSWORD")), Host: net.JoinHostPort(host, port), Path: "/" + os.Getenv("PRODUCT_DB_DB")}
	return u.String()
}
