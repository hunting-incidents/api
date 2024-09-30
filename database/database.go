package database

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations
var migrations embed.FS

func Migrate() error {

	d, err := iofs.New(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("Unable to create source instance: %w", err)
	}
	defer func() {
		if err := d.Close(); err != nil {
			slog.Error("Failed to close source instance: %v", "err", err)
		}
	}()

	m, err := migrate.NewWithSourceInstance("iofs", d, connectionString())
	if err != nil {
		return fmt.Errorf("Unable to create migration instance: %w", err)
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			slog.Info("No migrations to apply")
			return nil
		}
		return fmt.Errorf("Unable to apply migrations: %w", err)
	}

	return nil
}

var conn *pgxpool.Pool

// Init initializes the database connection
// It returns the initialized connection or an error
// It's the users responsibility to close the connection
// It's an error to call this function multiple times
func Init() (*pgxpool.Pool, error) {
	if conn != nil {
		return nil, fmt.Errorf("Database connection already initialized")
	}

	var err error
	conn, err = pgxpool.New(context.Background(), connectionString())
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	return conn, nil
}

// Get returns the initialized database connection instance
// If the connection is not initialized, it panics
func Get() *pgxpool.Pool {
	if conn == nil {
		panic("Database connection not initialized")
	}

	return conn
}

func connectionString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		v.GetString(DBUser),
		v.GetString(DBPassword),
		v.GetString(DBHost),
		v.GetInt(DBPort),
		v.GetString(DBDatabase),
		v.GetString(DBSSLMode),
	)
}
