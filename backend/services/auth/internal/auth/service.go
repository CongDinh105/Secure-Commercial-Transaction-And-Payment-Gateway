package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidRefresh = errors.New("invalid refresh token")

type User struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	HashedPassword string `json:"hashed_password"`
}

type UserClient interface {
	GetByEmail(context.Context, string) (User, error)
	GetByID(context.Context, string) (User, error)
}

type TokenRepository interface {
	Store(context.Context, string, string, time.Time) error
	Find(context.Context, string) (string, time.Time, error)
	Delete(context.Context, string) error
}

type Service struct {
	tokens TokenRepository
	users  UserClient
	secret []byte
}

func NewService(tokens TokenRepository, users UserClient, secret string) *Service {
	return &Service{tokens: tokens, users: users, secret: []byte(secret)}
}

type Claims struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
}

func (s *Service) Login(ctx context.Context, email, password string) (string, string, error) {
	u, err := s.users.GetByEmail(ctx, strings.TrimSpace(email))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.HashedPassword), []byte(password)) != nil {
		return "", "", ErrInvalidCredentials
	}
	now := time.Now().UTC()
	access, err := s.sign(Claims{Sub: u.ID, Email: u.Email, Role: u.Role, Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix()})
	if err != nil {
		return "", "", err
	}
	refreshBytes := make([]byte, 32)
	if _, err = rand.Read(refreshBytes); err != nil {
		return "", "", err
	}
	refresh := base64.RawURLEncoding.EncodeToString(refreshBytes)
	if err = s.tokens.Store(ctx, u.ID, refresh, now.Add(7*24*time.Hour)); err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (s *Service) Refresh(ctx context.Context, raw string) (string, error) {
	userID, expires, err := s.tokens.Find(ctx, raw)
	if err != nil || !expires.After(time.Now()) {
		return "", ErrInvalidRefresh
	}
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	now := time.Now().UTC()
	return s.sign(Claims{Sub: u.ID, Email: u.Email, Role: u.Role, Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix()})
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	return s.tokens.Delete(ctx, raw)
}

func (s *Service) sign(c Claims) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	return body + "." + base64.RawURLEncoding.EncodeToString(hmacSHA256(s.secret, body)), nil
}

func hmacSHA256(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(value))
	return h.Sum(nil)
}

func (s *Service) ValidateAccess(raw string) (Claims, error) {
	var c Claims
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return c, fmt.Errorf("invalid token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, hmacSHA256(s.secret, parts[0]+"."+parts[1])) {
		return c, fmt.Errorf("invalid token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &c) != nil || c.Exp <= time.Now().Unix() {
		return Claims{}, fmt.Errorf("invalid token")
	}
	return c, nil
}
