package main

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/hunting-incidents/api/database"
	"github.com/hunting-incidents/api/router"
	"golang.org/x/exp/slog"
)

func main() {

	db, err := database.Init()
	if err != nil {
		slog.Error("Failed to initialize database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.Migrate(); err != nil {
		slog.Error("Failed to apply migrations", "err", err)
		os.Exit(1)
	}

	handler, err := router.New()
	if err != nil {
		slog.Error("Failed to create router", "err", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	slog.Info("Server ready to start", "addr", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			slog.Info("Server shutdown")
			return
		}
		slog.Error("Failed to start server", "err", err)
		os.Exit(1)
	}
}
