package incidents

import "time"

type Incident struct {
	ID               int       `json:"id"`
	IncidentTypeID   int       `json:"incident_type_id"`
	IncidentTargetID int       `json:"incident_target_id"`
	IncidentCauseID  int       `json:"incident_cause_id"`
	Date             time.Time `json:"date"`
	TownID           int       `json:"town_id"`
	// TODO: determine how to display data on map
	//   Can either have a dedicated endpoint for fetching incidents with coordinates (geojson with incident ID)
	//   Or include coordinates in the incident object and add them to the map
	// FIXME: need the ui to test what is best
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	DeletedAt      time.Time `json:"deleted_at"`
	IncidentStatus string    `json:"incident_status"`
}
