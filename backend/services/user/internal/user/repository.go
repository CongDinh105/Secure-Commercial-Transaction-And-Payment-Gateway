package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailTaken = errors.New("email already exists")

type Repository interface {
	Create(ctx context.Context, email, password, role string) (User, error)
	GetByEmail(ctx context.Context, email string) (AuthUser, error)
	GetByID(ctx context.Context, id string) (AuthUser, error)
}

type AuthUser struct {
	ID, Email, Role, HashedPassword string
}

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (repo *PostgresRepository) Create(ctx context.Context, email, password, role string) (User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	var created User
	err = repo.pool.QueryRow(ctx, `
		INSERT INTO users (email, hashed_password, role)
		VALUES ($1, $2, $3)
		RETURNING id::text, email, role, created_at, updated_at
	`, email, string(hashedPassword), role).Scan(
		&created.ID, &created.Email, &created.Role, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	return created, nil
}

func (repo *PostgresRepository) GetByEmail(ctx context.Context, email string) (AuthUser, error) {
	var user AuthUser
	err := repo.pool.QueryRow(ctx, `SELECT id::text, email, role, hashed_password FROM users WHERE email = $1`, email).Scan(
		&user.ID, &user.Email, &user.Role, &user.HashedPassword,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrUserNotFound
	}
	return user, err
}

func (repo *PostgresRepository) GetByID(ctx context.Context, id string) (AuthUser, error) {
	var user AuthUser
	err := repo.pool.QueryRow(ctx, `SELECT id::text, email, role, hashed_password FROM users WHERE id = $1`, id).Scan(&user.ID, &user.Email, &user.Role, &user.HashedPassword)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrUserNotFound
	}
	return user, err
}
