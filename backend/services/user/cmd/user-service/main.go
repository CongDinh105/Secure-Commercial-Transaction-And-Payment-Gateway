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

	"nopaynogain/backend/services/user/internal/user"
)

func main() {
	pool, err := pgxpool.New(context.Background(), databaseURL())
	if err != nil {
		log.Fatalf("configure database connection: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: user.NewHandler(user.NewPostgresRepository(pool)),
	}
	log.Printf("user service listening on %s", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func databaseURL() string {
	for _, key := range []string{"USER_DB_DB", "USER_DB_USER", "USER_DB_PASSWORD"} {
		if os.Getenv(key) == "" {
			log.Fatalf("required environment variable %s is not set", key)
		}
	}
	host := valueOrDefault("DB_HOST", "localhost")
	port := valueOrDefault("DB_PORT", "5432")
	connection := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("USER_DB_USER"), os.Getenv("USER_DB_PASSWORD")),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   "/" + os.Getenv("USER_DB_DB"),
	}
	return connection.String()
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
