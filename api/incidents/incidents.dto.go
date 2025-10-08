package incidents

import (
	"time"

	"github.com/hunting-incidents/api/api/shared"
	"github.com/lib/pq"
)

type Incident struct {
	ID             int         `json:"id"`
	IncidentType   string      `json:"incident_type"`
	IncidentTarget string      `json:"incident_target"`
	IncidentCause  string      `json:"incident_cause"`
	Date           time.Time   `json:"date"`
	TownID         int         `json:"town_id"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      pq.NullTime `json:"updated_at"`
	DeletedAt      pq.NullTime `json:"deleted_at"`
	IncidentStatus string      `json:"incident_status"`
}

// BaseIncidentFilter contains the common filtering options for incidents
type BaseIncidentFilter struct {
	IncidentType   string `query:"incident_type,omitempty"`
	IncidentTarget string `query:"incident_target,omitempty"`
	IncidentCause  string `query:"incident_cause,omitempty"`
	StartingDate   string `query:"starting_date,omitempty"`
	EndingDate     string `query:"ending_date,omitempty"`
	FullTextSearch string `query:"full_text_search,omitempty"`
	Status         string `query:"status,omitempty"`
}

// ListIncidentsFilter combines base filtering with paging for listing incidents
type ListIncidentsFilter struct {
	BaseIncidentFilter
	shared.PagingRequest
}

// GeoJSONIncidentsFilter combines base filtering with geo area and zoom for GeoJSON requests
type GeoJSONIncidentsFilter struct {
	BaseIncidentFilter
	GeoBox string `query:"geo_box,omitempty"` // Format: "minX,minY,maxX,maxY" in WGS84
	Zoom   int    `query:"zoom,omitempty"`    // Map zoom level for optimization
}
