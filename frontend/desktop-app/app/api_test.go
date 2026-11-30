package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func testToken(exp time.Time) string {
	claims, _ := json.Marshal(map[string]int64{"exp": exp.Unix()})
	return "header." + base64.RawURLEncoding.EncodeToString(claims) + ".signature"
}

func TestRegistrationLoginRefreshLogoutFlow(t *testing.T) {
	var registration, login, refresh, logout int
	backend := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/users":
			registration++
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode registration: %v", err)
			}
			if body["role"] != "buyer" || body["email"] != "person@example.com" {
				t.Errorf("unexpected registration body: %#v", body)
			}
			w.WriteHeader(http.StatusCreated)
		case "/api/auth/login":
			login++
			http.SetCookie(w, &http.Cookie{Name: "access_token", Value: testToken(time.Now().Add(15 * time.Minute)), Path: "/", HttpOnly: true})
			http.SetCookie(w, &http.Cookie{Name: "refresh_token", Value: "opaque-refresh", Path: "/api/auth", HttpOnly: true})
			w.WriteHeader(http.StatusNoContent)
		case "/api/auth/validate":
			if _, err := r.Cookie("access_token"); err != nil {
				t.Errorf("access cookie not sent to validation: %v", err)
			}
			w.WriteHeader(http.StatusNoContent)
		case "/api/auth/refresh":
			refresh++
			if _, err := r.Cookie("refresh_token"); err != nil {
				t.Errorf("refresh cookie not sent: %v", err)
			}
			http.SetCookie(w, &http.Cookie{Name: "access_token", Value: testToken(time.Now().Add(15 * time.Minute)), Path: "/", HttpOnly: true})
			w.WriteHeader(http.StatusNoContent)
		case "/api/auth/logout":
			logout++
			if _, err := r.Cookie("refresh_token"); err != nil {
				t.Errorf("refresh cookie not sent to logout: %v", err)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		recorder := &responseRecorder{header: make(http.Header)}
		backend.ServeHTTP(recorder, request)
		return &http.Response{StatusCode: recorder.status, Header: recorder.header, Body: io.NopCloser(strings.NewReader(recorder.body.String())), Request: request}, nil
	})
	jar, _ := cookiejar.New(nil)
	client := NewAPIClient("http://backend.test", &http.Client{Jar: jar, Transport: transport})
	ctx := context.Background()
	if err := client.Register(ctx, "person@example.com", "correct horse"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := client.Login(ctx, "person@example.com", "correct horse"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if active, err := client.EnsureSession(ctx); err != nil || !active {
		t.Fatalf("active session before expiry: active=%v err=%v", active, err)
	}
	// Simulate the access token entering the refresh window while preserving the issued refresh cookie.
	client.mu.Lock()
	client.expiresAt = time.Now().Add(10 * time.Second)
	client.mu.Unlock()
	if active, err := client.EnsureSession(ctx); err != nil || !active {
		t.Fatalf("refresh session: active=%v err=%v", active, err)
	}
	if err := client.Logout(ctx); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if active, err := client.EnsureSession(ctx); err != nil || active {
		t.Fatalf("session after logout: active=%v err=%v", active, err)
	}
	if registration != 1 || login != 1 || refresh != 1 || logout != 1 {
		t.Fatalf("unexpected request counts: register=%d login=%d refresh=%d logout=%d", registration, login, refresh, logout)
	}
}

type responseRecorder struct {
	header http.Header
	status int
	body   strings.Builder
}

func (r *responseRecorder) Header() http.Header    { return r.header }
func (r *responseRecorder) WriteHeader(status int) { r.status = status }
func (r *responseRecorder) Write(value []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(value)
}

func TestRegistrationRejectsInvalidCredentials(t *testing.T) {
	client := NewAPIClient("http://localhost", &http.Client{})
	if err := client.Register(context.Background(), "invalid", "password"); err == nil || !strings.Contains(err.Error(), "email") {
		t.Fatalf("expected email validation error, got %v", err)
	}
	if err := client.Register(context.Background(), "person@example.com", strings.Repeat("x", 73)); err == nil {
		t.Fatal("expected password length validation error")
	}
}

func TestLoadBackendURL(t *testing.T) {
	t.Setenv("BACKEND_URL", "https://api.example.test/")
	got, err := loadBackendURL()
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://api.example.test" {
		t.Fatalf("unexpected normalized URL: %q", got)
	}
}
