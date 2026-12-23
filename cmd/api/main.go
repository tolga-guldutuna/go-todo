package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"
	"github.com/tolga-guldutuna/go-todo/internal/config"
	"github.com/tolga-guldutuna/go-todo/internal/db"
	_ "github.com/tolga-guldutuna/go-todo/internal/docs"
	"github.com/tolga-guldutuna/go-todo/internal/todo"
)

//go:generate go tool swag init --dir .,../../internal/todo --generalInfo main.go --output ../../internal/docs

// @title           Go Todo API
// @version         1.0
// @description     Simple layered todo API in Go.
// @BasePath        /
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	pool, err := db.NewPool(connectCtx, cfg.DB_DSN)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()

	handler := todo.NewHandler(todo.NewService(todo.NewRepository(pool)))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		checkCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(checkCtx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	log.Printf("API listening on %s", cfg.Addr)

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
