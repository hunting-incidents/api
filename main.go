package main

import (
	"context"
	"os"

	"github.com/hunting-incidents/api/database"
	"golang.org/x/exp/slog"
)

func main() {

	db, err := database.Init()
	if err != nil {
		slog.Error("Failed to initialize database", "err", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(context.Background()); err != nil {
			slog.Error("Failed to close database connection", "err", err)
		}
	}()

	if err := database.Migrate(); err != nil {
		slog.Error("Failed to apply migrations", "err", err)
		os.Exit(1)
	}
}
