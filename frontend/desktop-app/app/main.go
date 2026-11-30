package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	assetserveroptions "github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed web/*
var webAssets embed.FS

type App struct {
	ctx context.Context
	api *APIClient
}

func NewApp() (*App, error) {
	baseURL, err := loadBackendURL()
	if err != nil {
		return nil, err
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &App{api: NewAPIClient(baseURL, &http.Client{Jar: jar, Timeout: 15 * time.Second})}, nil
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) Register(email, password string) error {
	return a.api.Register(a.ctx, email, password)
}

func (a *App) Login(email, password string) error {
	return a.api.Login(a.ctx, email, password)
}

func (a *App) Logout() error { return a.api.Logout(a.ctx) }

// EnsureSession refreshes the in-memory access token when it is close to expiry.
func (a *App) EnsureSession() (bool, error) { return a.api.EnsureSession(a.ctx) }

func main() {
	app, err := NewApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := wails.Run(&options.App{
		Title: "NoPayNoGain",
		Width: 960, Height: 680, MinWidth: 720, MinHeight: 520,
		AssetServer: &assetserveroptions.Options{Assets: mustWebFS()},
		OnStartup:   app.startup,
		Bind:        []interface{}{app},
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func mustWebFS() fs.FS {
	assets, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(err)
	}
	return assets
}
