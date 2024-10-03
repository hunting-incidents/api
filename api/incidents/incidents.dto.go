package incidents

import (
	"time"

	"github.com/lib/pq"
)

type Incident struct {
	ID               int         `json:"id"`
	IncidentTypeID   int         `json:"incident_type_id"`
	IncidentTargetID int         `json:"incident_target_id"`
	IncidentCauseID  int         `json:"incident_cause_id"`
	Date             time.Time   `json:"date"`
	TownID           int         `json:"town_id"`
	Title            string      `json:"title"`
	Description      string      `json:"description"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        pq.NullTime `json:"updated_at"`
	DeletedAt        pq.NullTime `json:"deleted_at"`
	IncidentStatus   string      `json:"incident_status"`
}
