package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"nopaynogain/backend/services/auth/internal/auth"
)

func main() {
	for _, key := range []string{"AUTH_DB_DB", "AUTH_DB_USER", "AUTH_DB_PASSWORD", "JWT_SECRET", "USER_GRPC_ADDRESS"} {
		if os.Getenv(key) == "" {
			log.Fatalf("required environment variable %s is not set", key)
		}
	}
	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 bytes")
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
	conn, err := grpc.NewClient(os.Getenv("USER_GRPC_ADDRESS"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect to user service: %v", err)
	}
	defer conn.Close()
	tokens := auth.NewPostgresTokenRepository(pool)
	srv := &http.Server{Addr: ":8080", Handler: auth.NewHandler(auth.NewService(tokens, auth.NewGRPCUserClient(conn), os.Getenv("JWT_SECRET")))}
	log.Printf("auth service listening on %s", srv.Addr)
	if err = srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
func databaseURL() string {
	host := env("AUTH_DB_HOST", "localhost")
	port := env("AUTH_DB_PORT", "5432")
	u := url.URL{Scheme: "postgres", User: url.UserPassword(os.Getenv("AUTH_DB_USER"), os.Getenv("AUTH_DB_PASSWORD")), Host: fmt.Sprintf("%s:%s", host, port), Path: "/" + os.Getenv("AUTH_DB_DB")}
	return u.String()
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
