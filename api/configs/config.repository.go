package configs

import (
	"context"
	"fmt"

	"github.com/hunting-incidents/api/database"
	"github.com/jackc/pgx/v5"
)

type EnumConfig struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Repository interface {
	IncidentTypes(ctx context.Context) ([]EnumConfig, error)
	IncidentTargets(ctx context.Context) ([]EnumConfig, error)
	IncidentCauses(ctx context.Context) ([]EnumConfig, error)
	IncidentStatus(ctx context.Context) ([]EnumConfig, error)
}

type configRepository struct {
}

func NewRepository() Repository {
	return &configRepository{}
}

func (r *configRepository) IncidentTypes(ctx context.Context) ([]EnumConfig, error) {
	rows, err := database.Get().Query(
		ctx,
		`SELECT id, label, description FROM incident_types`,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to query incident types: %w", err)
	}
	defer rows.Close()

	var configs []EnumConfig

	current := EnumConfig{}
	if _, err := pgx.ForEachRow(rows, []any{&current.ID, &current.Name, &current.Description}, func() error {
		configs = append(configs, current)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("Failed to iterate over incident types: %w", err)
	}

	return configs, nil
}

func (r *configRepository) IncidentTargets(ctx context.Context) ([]EnumConfig, error) {
	rows, err := database.Get().Query(
		ctx,
		`SELECT id, label, description FROM incident_targets`,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to query incident targets: %w", err)
	}
	defer rows.Close()

	var configs []EnumConfig

	current := EnumConfig{}
	if _, err := pgx.ForEachRow(rows, []any{&current.ID, &current.Name, &current.Description}, func() error {
		configs = append(configs, current)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("Failed to iterate over incident targets: %w", err)
	}

	return configs, nil
}

func (r *configRepository) IncidentCauses(ctx context.Context) ([]EnumConfig, error) {
	rows, err := database.Get().Query(
		ctx,
		`SELECT id, label, description FROM incident_causes`,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to query incident causes: %w", err)
	}
	defer rows.Close()

	var configs []EnumConfig

	current := EnumConfig{}
	if _, err := pgx.ForEachRow(rows, []any{&current.ID, &current.Name, &current.Description}, func() error {
		configs = append(configs, current)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("Failed to iterate over incident causes: %w", err)
	}

	return configs, nil
}

func (r *configRepository) IncidentStatus(ctx context.Context) ([]EnumConfig, error) {
	rows, err := database.Get().Query(
		ctx,
		`SELECT id, label, description FROM incident_status`,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to query incident status: %w", err)
	}
	defer rows.Close()

	var configs []EnumConfig

	current := EnumConfig{}
	if _, err := pgx.ForEachRow(rows, []any{&current.ID, &current.Name, &current.Description}, func() error {
		configs = append(configs, current)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("Failed to iterate over incident status: %w", err)
	}

	return configs, nil
}
