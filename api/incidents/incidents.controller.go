package incidents

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/hunting-incidents/api/api/shared"
)

type Incidents struct {
	repo Repository
}

func New(repo Repository) *Incidents {
	return &Incidents{
		repo: repo,
	}
}

func (c *Incidents) ListIncidents(w http.ResponseWriter, r *http.Request) {

	filter := FilterIncidents{}

	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
			slog.Error("Failed to decode request body", "err", err)
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}
	}

	if filter.PageSize == 0 {
		filter.PageSize = 10
	} else if filter.PageSize > 100 {
		filter.PageSize = 100
	}

	incidents, total, err := c.repo.ListIncidents(r.Context(), filter)
	if err != nil {
		slog.Error("Failed to fetch incidents", "err", err)
		http.Error(w, "Failed to fetch incidents", http.StatusInternalServerError)
		return
	}

	if len(incidents) == 0 {
		incidents = []Incident{}
	}

	res := shared.PagingResponse[Incident]{
		Data:     incidents,
		Total:    total,
		PageSize: filter.PageSize,
		Page:     filter.Page,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Failed to encode incidents", "err", err)
		http.Error(w, "Failed to encode incidents", http.StatusInternalServerError)
		return
	}

	return
}

func (c *Incidents) ListIncidentsGeoJSON(w http.ResponseWriter, r *http.Request) {

	filter := FilterIncidents{}

	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
			slog.Error("Failed to decode request body", "err", err)
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}
	}

	if filter.PageSize == 0 {
		filter.PageSize = 100
	} else if filter.PageSize > 1000 {
		filter.PageSize = 1000
	}

	incidentsGeoJSON, err := c.repo.ListIncidentsGeoJSON(r.Context(), filter)
	if err != nil {
		slog.Error("Failed to fetch incidents geojson", "err", err)
		http.Error(w, "Failed to fetch incidents geojson", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(incidentsGeoJSON); err != nil {
		slog.Error("Failed to write incidents geojson", "err", err)
		http.Error(w, "Failed to write incidents geojson", http.StatusInternalServerError)
		return
	}

	return
}
