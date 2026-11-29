package auth

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTokenRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTokenRepository(pool *pgxpool.Pool) *PostgresTokenRepository {
	return &PostgresTokenRepository{pool: pool}
}

func (repo *PostgresTokenRepository) Store(ctx context.Context, userID, token string, expiresAt time.Time) error {
	hash := sha256.Sum256([]byte(token))
	_, err := repo.pool.Exec(ctx, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, userID, hash[:], expiresAt)
	return err
}

func (repo *PostgresTokenRepository) Find(ctx context.Context, token string) (string, time.Time, error) {
	hash := sha256.Sum256([]byte(token))
	var userID string
	var expiresAt time.Time
	err := repo.pool.QueryRow(ctx, `SELECT user_id::text,expires_at FROM refresh_tokens WHERE token_hash=$1`, hash[:]).Scan(&userID, &expiresAt)
	return userID, expiresAt, err
}

func (repo *PostgresTokenRepository) Delete(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	_, err := repo.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE token_hash=$1`, hash[:])
	return err
}
