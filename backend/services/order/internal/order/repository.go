package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("order not found")

type ItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}
type Item struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int32  `json:"quantity"`
	UnitPrice   int64  `json:"unit_price"`
	Currency    string `json:"currency"`
}
type Order struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Status      string    `json:"status"`
	TotalAmount int64     `json:"total_amount"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Items       []Item    `json:"items"`
}
type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (repo *Repository) Create(ctx context.Context, userID string, items []ItemInput, products ProductClient) (Order, error) {
	if len(items) == 0 {
		return Order{}, errors.New("at least one item is required")
	}
	seen := map[string]bool{}
	snapshot := make([]Item, 0, len(items))
	var total int64
	for _, in := range items {
		if in.Quantity <= 0 || seen[in.ProductID] {
			return Order{}, errors.New("invalid or duplicate item")
		}
		seen[in.ProductID] = true
		p, err := products.GetProduct(ctx, in.ProductID)
		if err != nil {
			return Order{}, fmt.Errorf("product lookup: %w", err)
		}
		if p.Currency != "VND" || p.Price <= 0 || int64(in.Quantity) > int64(^uint32(0)>>1)/p.Price {
			return Order{}, errors.New("invalid product price or total")
		}
		line := p.Price * int64(in.Quantity)
		if total > int64(^uint64(0)>>1)-line {
			return Order{}, errors.New("order total overflow")
		}
		total += line
		snapshot = append(snapshot, Item{ProductID: p.ID, ProductName: p.ProductName, Quantity: in.Quantity, UnitPrice: p.Price, Currency: p.Currency})
	}
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	var out Order
	err = tx.QueryRow(ctx, `INSERT INTO orders(user_id,total_amount) VALUES($1,$2) RETURNING id::text,user_id::text,status,total_amount,currency,created_at,updated_at`, userID, total).Scan(&out.ID, &out.UserID, &out.Status, &out.TotalAmount, &out.Currency, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return Order{}, err
	}
	reserved := make([]Item, 0, len(snapshot))
	for _, item := range snapshot {
		if err = products.AdjustStock(ctx, item.ProductID, -item.Quantity); err != nil {
			restoreStock(ctx, products, reserved)
			return Order{}, fmt.Errorf("reserve stock: %w", err)
		}
		reserved = append(reserved, item)
		_, err = tx.Exec(ctx, `INSERT INTO order_items(order_id,product_id,product_name,quantity,unit_price,currency) VALUES($1,$2,$3,$4,$5,$6)`, out.ID, item.ProductID, item.ProductName, item.Quantity, item.UnitPrice, item.Currency)
		if err != nil {
			restoreStock(ctx, products, reserved)
			return Order{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		restoreStock(ctx, products, reserved)
		return Order{}, err
	}
	out.Items = snapshot
	return out, nil
}

func (repo *Repository) List(ctx context.Context, userID string) ([]Order, error) {
	rows, err := repo.pool.Query(ctx, `SELECT id::text,user_id::text,status,total_amount,currency,created_at,updated_at FROM orders WHERE user_id=$1 ORDER BY created_at DESC,id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		var o Order
		if err = rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.Currency, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Items, err = repo.items(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
func (repo *Repository) items(ctx context.Context, id string) ([]Item, error) {
	rows, err := repo.pool.Query(ctx, `SELECT product_id::text,product_name,quantity,unit_price,currency FROM order_items WHERE order_id=$1 ORDER BY created_at,id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var item Item
		if err = rows.Scan(&item.ProductID, &item.ProductName, &item.Quantity, &item.UnitPrice, &item.Currency); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repo *Repository) Cancel(ctx context.Context, id, userID string, products ProductClient) (Order, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	var out Order
	err = tx.QueryRow(ctx, `SELECT id::text,user_id::text,status,total_amount,currency,created_at,updated_at FROM orders WHERE id=$1 AND user_id=$2 FOR UPDATE`, id, userID).Scan(&out.ID, &out.UserID, &out.Status, &out.TotalAmount, &out.Currency, &out.CreatedAt, &out.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	if out.Status == "cancelled" {
		out.Items, err = repo.items(ctx, id)
		return out, err
	}
	if out.Status != "pending" {
		return Order{}, errors.New("order cannot be cancelled")
	}
	items, err := repo.items(ctx, id)
	if err != nil {
		return Order{}, err
	}
	restored := make([]Item, 0, len(items))
	for _, item := range items {
		if err = products.AdjustStock(ctx, item.ProductID, item.Quantity); err != nil {
			adjustStockItems(ctx, products, restored, -1)
			return Order{}, fmt.Errorf("restore stock: %w", err)
		}
		restored = append(restored, item)
	}
	err = tx.QueryRow(ctx, `UPDATE orders SET status='cancelled',updated_at=now() WHERE id=$1 RETURNING status,updated_at`, id).Scan(&out.Status, &out.UpdatedAt)
	if err != nil {
		adjustStockItems(ctx, products, restored, -1)
		return Order{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		adjustStockItems(ctx, products, restored, -1)
		return Order{}, err
	}
	out.Items = items
	return out, nil
}
func restoreStock(ctx context.Context, p ProductClient, items []Item) {
	adjustStockItems(ctx, p, items, 1)
}
func adjustStockItems(ctx context.Context, p ProductClient, items []Item, direction int32) {
	for i := len(items) - 1; i >= 0; i-- {
		_ = p.AdjustStock(ctx, items[i].ProductID, direction*items[i].Quantity)
	}
}
