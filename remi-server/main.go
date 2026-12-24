// Command remi is a self-hosted personal reminder service: a single binary
// serving the API, the embedded web UI and the scheduler that delivers
// reminders through Telegram, email and WhatsApp.
package main

import (
	"bufio"
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the scratch image ships no zoneinfo
)

//go:embed all:web
var webFS embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	loadDotEnv(".env")
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	store, err := OpenStore(env("REMI_DB_PATH", "data/remi.db"))
	if err != nil {
		return err
	}
	auth, err := NewAuth(store, os.Getenv("REMI_PASSWORD"))
	if err != nil {
		return err
	}
	app := &App{store: store, auth: auth}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go app.scheduler(ctx)

	srv := &http.Server{
		Addr:              ":" + env("REMI_PORT", "8000"),
		Handler:           securityHeaders(app.routes()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second, // "Probar canales" waits on up to three providers
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("remi listening", "addr", srv.Addr, "tz", time.Local.String(), "channels", ConfiguredChannels())
	if os.Getenv("REMI_PASSWORD") == "" {
		slog.Warn("REMI_PASSWORD is empty: the web UI is open to anyone who can reach it")
	}

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func (a *App) routes() http.Handler {
	static, _ := fs.Sub(webFS, "web")
	api := http.NewServeMux()
	api.HandleFunc("GET /api/config", a.config)
	api.HandleFunc("PUT /api/settings", a.saveSettings)
	api.HandleFunc("GET /api/reminders", a.listReminders)
	api.HandleFunc("POST /api/reminders", a.saveReminder)
	api.HandleFunc("PUT /api/reminders/{id}", a.saveReminder)
	api.HandleFunc("DELETE /api/reminders/{id}", a.deleteReminder)
	api.HandleFunc("POST /api/reminders/{id}/send", a.sendNow)
	api.HandleFunc("POST /api/preview", a.preview)
	api.HandleFunc("GET /api/events", a.events)
	api.HandleFunc("GET /api/today", a.todayList)
	api.HandleFunc("POST /api/test", a.testChannels)

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(static)) // method-less so it doesn't conflict with "/api/"
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/session", a.auth.session)
	mux.HandleFunc("POST /api/login", a.auth.login)
	mux.HandleFunc("POST /api/logout", a.auth.logout)
	mux.Handle("/api/", a.auth.protect(api))
	return mux
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv loads a .env file for local runs; in Docker, compose injects it.
// Real environment variables win over the file.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// healthcheck backs the Docker HEALTHCHECK: the scratch image has no curl.
func healthcheck() int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + env("REMI_PORT", "8000") + "/healthz")
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

var errNotFound = errors.New("no encontrado")
