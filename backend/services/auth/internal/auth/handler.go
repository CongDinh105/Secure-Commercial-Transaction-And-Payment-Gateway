package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) http.Handler {
	h := &Handler{service: service}
	m := http.NewServeMux()
	m.HandleFunc("POST /auth/login", h.login)
	m.HandleFunc("POST /auth/refresh", h.refresh)
	m.HandleFunc("POST /auth/logout", h.logout)
	return m
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) || strings.TrimSpace(in.Email) == "" || in.Password == "" {
		writeError(w, 400, "email and password are required")
		return
	}
	access, refresh, err := h.service.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			writeError(w, 401, "invalid email or password")
		} else {
			writeError(w, 500, "login failed")
		}
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "access_token", Value: access, Path: "/", HttpOnly: true, Secure: secureCookie(), SameSite: http.SameSiteLaxMode, MaxAge: 900})
	http.SetCookie(w, &http.Cookie{Name: "refresh_token", Value: refresh, Path: "/api/auth", HttpOnly: true, Secure: secureCookie(), SameSite: http.SameSiteStrictMode, MaxAge: 604800})
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("refresh_token")
	if err != nil {
		writeError(w, 401, "refresh token required")
		return
	}
	access, err := h.service.Refresh(r.Context(), c.Value)
	if err != nil {
		writeError(w, 401, "invalid refresh token")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "access_token", Value: access, Path: "/", HttpOnly: true, Secure: secureCookie(), SameSite: http.SameSiteLaxMode, MaxAge: 900})
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("refresh_token")
	if err == nil {
		if err = h.service.Logout(r.Context(), c.Value); err != nil {
			writeError(w, 500, "logout failed")
			return
		}
	}
	expireCookie(w, "access_token", "/")
	expireCookie(w, "refresh_token", "/api/auth")
	w.WriteHeader(http.StatusNoContent)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return false
	}
	return d.Decode(&struct{}{}) == io.EOF
}
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
func secureCookie() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true")
}

func expireCookie(w http.ResponseWriter, name, path string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: path, HttpOnly: true, Secure: secureCookie(), SameSite: http.SameSiteStrictMode, MaxAge: -1, Expires: time.Unix(1, 0)})
}
