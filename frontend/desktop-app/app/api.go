package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type APIClient struct {
	baseURL     string
	http        *http.Client
	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

func NewAPIClient(baseURL string, client *http.Client) *APIClient {
	return &APIClient{baseURL: strings.TrimRight(baseURL, "/"), http: client}
}

func (c *APIClient) Register(ctx context.Context, email, password string) error {
	if err := validateCredentials(email, password); err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, "/api/users", map[string]string{"email": strings.TrimSpace(email), "password": password, "role": "buyer"}, false)
}

func (c *APIClient) Login(ctx context.Context, email, password string) error {
	if err := validateCredentials(email, password); err != nil {
		return err
	}
	if err := c.request(ctx, http.MethodPost, "/api/auth/login", map[string]string{"email": strings.TrimSpace(email), "password": password}, false); err != nil {
		return err
	}
	// Access cookies are HttpOnly, so read the cookie set by the API into Go memory.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/auth/validate", nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("login succeeded but session check failed: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("login did not establish a valid session")
	}
	// The gateway accepts Bearer tokens, but the current login API returns cookies only.
	// Keep the access cookie in process memory and send it as a bearer token on refresh-aware calls.
	access := cookieValue(c.http.Jar, c.baseURL, "access_token")
	if access == "" {
		return errors.New("login response did not include an access token")
	}
	expiresAt, err := jwtExpiry(access)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.accessToken, c.expiresAt = access, expiresAt
	c.mu.Unlock()
	return nil
}

func (c *APIClient) Logout(ctx context.Context) error {
	err := c.request(ctx, http.MethodPost, "/api/auth/logout", nil, false)
	c.mu.Lock()
	c.accessToken = ""
	c.expiresAt = time.Time{}
	c.mu.Unlock()
	return err
}

func (c *APIClient) EnsureSession(ctx context.Context) (bool, error) {
	c.mu.Lock()
	if c.accessToken == "" {
		c.mu.Unlock()
		return false, nil
	}
	if time.Until(c.expiresAt) > 30*time.Second {
		c.mu.Unlock()
		return true, nil
	}
	c.mu.Unlock()
	if err := c.request(ctx, http.MethodPost, "/api/auth/refresh", nil, false); err != nil {
		c.mu.Lock()
		c.accessToken = ""
		c.expiresAt = time.Time{}
		c.mu.Unlock()
		return false, err
	}
	access := cookieValue(c.http.Jar, c.baseURL, "access_token")
	expiresAt, err := jwtExpiry(access)
	if err != nil {
		return false, err
	}
	c.mu.Lock()
	c.accessToken, c.expiresAt = access, expiresAt
	c.mu.Unlock()
	return true, nil
}

func (c *APIClient) request(ctx context.Context, method, path string, body any, auth bool) error {
	var payload io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		payload = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		c.mu.Lock()
		token := c.accessToken
		c.mu.Unlock()
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach backend: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var apiErr struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&apiErr)
	if apiErr.Error == "" {
		apiErr.Error = http.StatusText(resp.StatusCode)
	}
	return fmt.Errorf("%s", apiErr.Error)
}

func validateCredentials(email, password string) error {
	if strings.TrimSpace(email) == "" || !strings.Contains(strings.TrimSpace(email), "@") {
		return errors.New("enter a valid email address")
	}
	if password == "" {
		return errors.New("enter your password")
	}
	if len(password) > 72 {
		return errors.New("password must be at most 72 bytes")
	}
	return nil
}

func cookieValue(jar http.CookieJar, baseURL, name string) string {
	req, err := http.NewRequest(http.MethodGet, baseURL, nil)
	if err != nil {
		return ""
	}
	for _, cookie := range jar.Cookies(req.URL) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

func jwtExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, errors.New("server returned an invalid access token")
	}
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, errors.New("server returned an invalid access token")
	}
	var data struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(claims, &data) != nil || data.Exp == 0 {
		return time.Time{}, errors.New("access token has no expiry")
	}
	return time.Unix(data.Exp, 0), nil
}
