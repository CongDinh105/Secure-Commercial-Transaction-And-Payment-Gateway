package product

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound          = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Product struct {
	ID          string    `json:"id"`
	ProductName string    `json:"product_name"`
	Currency    string    `json:"currency"`
	Price       int64     `json:"price"`
	Stock       int32     `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Repository interface {
	Create(context.Context, string, int64, int32) (Product, error)
	List(context.Context) ([]Product, error)
	GetByID(context.Context, string) (Product, error)
	AdjustStock(context.Context, string, int32) error
}

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (repo *PostgresRepository) Create(ctx context.Context, name string, price int64, stock int32) (Product, error) {
	var p Product
	err := repo.pool.QueryRow(ctx, `INSERT INTO products (product_name, price, stock) VALUES ($1,$2,$3) RETURNING id::text, product_name, currency, price, stock, created_at, updated_at`, name, price, stock).Scan(&p.ID, &p.ProductName, &p.Currency, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" {
		return Product{}, errors.New("invalid product values")
	}
	return p, err
}

func (repo *PostgresRepository) List(ctx context.Context) ([]Product, error) {
	rows, err := repo.pool.Query(ctx, `SELECT id::text, product_name, currency, price, stock, created_at, updated_at FROM products ORDER BY created_at DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err = rows.Scan(&p.ID, &p.ProductName, &p.Currency, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (repo *PostgresRepository) GetByID(ctx context.Context, id string) (Product, error) {
	var p Product
	err := repo.pool.QueryRow(ctx, `SELECT id::text, product_name, currency, price, stock, created_at, updated_at FROM products WHERE id=$1`, id).Scan(&p.ID, &p.ProductName, &p.Currency, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (repo *PostgresRepository) AdjustStock(ctx context.Context, id string, delta int32) error {
	if delta == 0 {
		return nil
	}
	var stock int32
	err := repo.pool.QueryRow(ctx, `UPDATE products SET stock = stock + $2, updated_at = now() WHERE id = $1 AND stock + $2 >= 0 RETURNING stock`, id, delta).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if e := repo.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id=$1)`, id).Scan(&exists); e != nil {
			return e
		}
		if !exists {
			return ErrNotFound
		}
		return ErrInsufficientStock
	}
	return err
}
