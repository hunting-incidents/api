package configs

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Config struct {
	repo Repository
}

func New(repo Repository) *Config {
	return &Config{
		repo: repo,
	}
}

// configHolder is a helper struct to hold the data
// it's mainly used to wrap the data in a json response object
type configHolder struct {
	Data any `json:"data"`
}

func (c *Config) IncidentTypes(w http.ResponseWriter, r *http.Request) {
	dataSet, err := c.repo.IncidentTypes(r.Context())
	if err != nil {
		slog.Error("Failed to fetch incident types", "err", err)
		http.Error(w, "Failed to fetch incident types", http.StatusInternalServerError)
	}

	res := configHolder{
		Data: dataSet,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Failed to encode incident types", "err", err)
		http.Error(w, "Failed to encode incident types", http.StatusInternalServerError)
	}

	return
}

func (c *Config) IncidentTargets(w http.ResponseWriter, r *http.Request) {
	dataSet, err := c.repo.IncidentTargets(r.Context())
	if err != nil {
		slog.Error("Failed to fetch incident targets", "err", err)
		http.Error(w, "Failed to fetch incident targets", http.StatusInternalServerError)
	}

	res := configHolder{
		Data: dataSet,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Failed to encode incident targets", "err", err)
		http.Error(w, "Failed to encode incident targets", http.StatusInternalServerError)
	}

	return
}

func (c *Config) IncidentCauses(w http.ResponseWriter, r *http.Request) {
	dataSet, err := c.repo.IncidentCauses(r.Context())
	if err != nil {
		slog.Error("Failed to fetch incident causes", "err", err)
		http.Error(w, "Failed to fetch incident causes", http.StatusInternalServerError)
	}

	res := configHolder{
		Data: dataSet,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Failed to encode incident causes", "err", err)
		http.Error(w, "Failed to encode incident causes", http.StatusInternalServerError)
	}

	return
}

func (c *Config) IncidentStatus(w http.ResponseWriter, r *http.Request) {
	dataSet, err := c.repo.IncidentStatus(r.Context())
	if err != nil {
		slog.Error("Failed to fetch incident status", "err", err)
		http.Error(w, "Failed to fetch incident status", http.StatusInternalServerError)
	}

	res := configHolder{
		Data: dataSet,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Failed to encode incident status", "err", err)
		http.Error(w, "Failed to encode incident status", http.StatusInternalServerError)
	}

	return
}
