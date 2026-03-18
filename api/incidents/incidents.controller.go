package incidents

import (
	"github.com/hunting-incidents/api/router/server"
)

type Incidents struct {
	repo Repository
	server.UnimplementedHandler
}

func New(repo Repository) *Incidents {
	return &Incidents{
		repo: repo,
	}
}

// func (c *Incidents) ListIncidents(w http.ResponseWriter, r *http.Request) {

// 	filter := ListIncidentsFilter{}
// 	if err := shared.ParseQueryParams(r.URL.Query(), &filter); err != nil {
// 		slog.Error("Failed to parse query params", "err", err)
// 		http.Error(w, "Failed to parse query params", http.StatusBadRequest)
// 		return
// 	}

// 	if filter.PageSize == 0 {
// 		filter.PageSize = 10
// 	} else if filter.PageSize > 100 {
// 		filter.PageSize = 100
// 	}

// 	incidents, total, err := c.repo.ListIncidents(r.Context(), filter)
// 	if err != nil {
// 		slog.Error("Failed to fetch incidents", "err", err)
// 		http.Error(w, "Failed to fetch incidents", http.StatusInternalServerError)
// 		return
// 	}

// 	if len(incidents) == 0 {
// 		incidents = []Incident{}
// 	}

// 	res := shared.PagingResponse[Incident]{
// 		Data:     incidents,
// 		Total:    total,
// 		PageSize: filter.PageSize,
// 		Page:     filter.Page,
// 	}

// 	if err := json.NewEncoder(w).Encode(res); err != nil {
// 		slog.Error("Failed to encode incidents", "err", err)
// 		http.Error(w, "Failed to encode incidents", http.StatusInternalServerError)
// 		return
// 	}

// }

// func (c *Incidents) ListIncidentsGeoJSON(w http.ResponseWriter, r *http.Request) {

// 	filter := GeoJSONIncidentsFilter{}
// 	if err := shared.ParseQueryParams(r.URL.Query(), &filter); err != nil {
// 		slog.Error("Failed to parse query params", "err", err)
// 		http.Error(w, "Failed to parse query params", http.StatusBadRequest)
// 		return
// 	}

// 	incidentsGeoJSON, err := c.repo.ListIncidentsGeoJSON(r.Context(), filter)
// 	if err != nil {
// 		slog.Error("Failed to fetch incidents geojson", "err", err)
// 		http.Error(w, "Failed to fetch incidents geojson", http.StatusInternalServerError)
// 		return
// 	}

// 	// Set appropriate content type for GeoJSON
// 	w.Header().Set("Content-Type", "application/geo+json")

// 	if _, err := w.Write(incidentsGeoJSON); err != nil {
// 		slog.Error("Failed to write incidents geojson", "err", err)
// 		http.Error(w, "Failed to write incidents geojson", http.StatusInternalServerError)
// 		return
// 	}

// }

// func (c *Incidents) GetIncident(w http.ResponseWriter, r *http.Request) {
// 	// Extract ID from URL path
// 	idStr := r.PathValue("id")
// 	if idStr == "" {
// 		http.Error(w, "Missing incident ID", http.StatusBadRequest)
// 		return
// 	}

// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
// 		return
// 	}

// 	incident, err := c.repo.GetIncident(r.Context(), id)
// 	if err != nil {
// 		if apperrors.IsNotFound(err) {
// 			http.Error(w, "Incident not found", http.StatusNotFound)
// 			return
// 		}
// 		slog.Error("Failed to fetch incident", "err", err, "id", id)
// 		http.Error(w, "Failed to fetch incident", http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	if err := json.NewEncoder(w).Encode(incident); err != nil {
// 		slog.Error("Failed to encode incident", "err", err)
// 		http.Error(w, "Failed to encode incident", http.StatusInternalServerError)
// 		return
// 	}
// }
