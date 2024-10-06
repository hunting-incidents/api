package incidents

import (
	"context"
	"fmt"
	"strings"

	"github.com/hunting-incidents/api/api/shared"
	"github.com/hunting-incidents/api/database"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	ListIncidents(ctx context.Context, filter FilterIncidents) (res []Incident, total int, err error)
	ListIncidentsGeoJSON(ctx context.Context, filter FilterIncidents) (data []byte, err error)
}

type incidentRepository struct {
}

func NewRepository() Repository {
	return &incidentRepository{}
}

type FilterIncidents struct {
	IncidentTypeID   int    `query:"incident_type,omitempty"`
	IncidentTargetID int    `query:"incident_target,omitempty"`
	IncidentCauseID  int    `query:"incident_cause,omitempty"`
	StartingDate     string `query:"starting_date,omitempty"`
	EndingDate       string `query:"ending_date,omitempty"`
	GeoBox           string `query:"geo_box,omitempty"` // TODO: define a format for this
	FullTextSearch   string `query:"full_text_search,omitempty"`
	Status           string `query:"status,omitempty"`

	shared.PagingRequest
}

func (r *incidentRepository) ListIncidents(ctx context.Context, filter FilterIncidents) ([]Incident, int, error) {

	filters := []string{}
	args := pgx.NamedArgs{}

	if filter.IncidentTypeID != 0 {
		filters = append(filters, "incident_type_id = @incident_type_id")
		args["incident_type_id"] = filter.IncidentTypeID
	}

	if filter.IncidentTargetID != 0 {
		filters = append(filters, "incident_target_id = @incident_target_id")
		args["incident_target_id"] = filter.IncidentTargetID
	}

	if filter.IncidentCauseID != 0 {
		filters = append(filters, "incident_cause_id = @incident_cause_id")
		args["incident_cause_id"] = filter.IncidentCauseID
	}

	if filter.StartingDate != "" {
		filters = append(filters, "date >= @starting_date")
		args["starting_date"] = filter.StartingDate
	}

	if filter.EndingDate != "" {
		filters = append(filters, "date <= @ending_date")
		args["ending_date"] = filter.EndingDate
	}

	if filter.GeoBox != "" {
		filters = append(filters, "ST_Contains(ST_MakeEnvelope(%s), location)")
	}

	if filter.FullTextSearch != "" {
		filters = append(filters, "incidents.ft_searchable @@ websearch_to_tsquery(@full_text_search)")
		args["full_text_search"] = filter.FullTextSearch
	}

	if filter.Status != "" {
		filters = append(filters, "incident_status = @status")
		args["status"] = filter.Status
	}

	countQuery := `SELECT COUNT(*) FROM incidents`

	if len(filters) > 0 {
		countQuery += " WHERE " + strings.Join(filters, " AND ")
	}

	var total int
	if err := database.Get().QueryRow(ctx, countQuery, args).Scan(&total); err != nil {
		return nil, -1, fmt.Errorf("Failed to count incidents: %w", err)
	}

	query := `SELECT 
		id,
		incident_type_id,
		incident_target_id,
		incident_cause_id,
		date,
		town_id,
		title,
		description,
		created_at,
		updated_at,
		deleted_at,
		incident_status
	FROM incidents`

	if len(filters) > 0 {
		query += " WHERE " + strings.Join(filters, " AND ")
	}

	rows, err := database.Get().Query(ctx, query, args)
	if err != nil {
		return nil, -1, fmt.Errorf("Failed to query incident types: %w", err)
	}
	defer rows.Close()

	var incidents []Incident

	current := Incident{}
	if _, err := pgx.ForEachRow(rows, []any{
		&current.ID,
		&current.IncidentTypeID,
		&current.IncidentTargetID,
		&current.IncidentCauseID,
		&current.Date,
		&current.TownID,
		&current.Title,
		&current.Description,
		&current.CreatedAt,
		&current.UpdatedAt,
		&current.DeletedAt,
		&current.IncidentStatus,
	}, func() error {
		incidents = append(incidents, current)
		return nil
	}); err != nil {
		return nil, -1, fmt.Errorf("Failed to iterate over incidents: %w", err)
	}

	return incidents, total, nil
}

func (r *incidentRepository) ListIncidentsGeoJSON(
	ctx context.Context,
	filter FilterIncidents,
) (data []byte, err error) {

	filters := []string{}
	args := pgx.NamedArgs{}

	if filter.IncidentTypeID != 0 {
		filters = append(filters, "incident_type_id = @incident_type_id")
		args["incident_type_id"] = filter.IncidentTypeID
	}

	if filter.IncidentTargetID != 0 {
		filters = append(filters, "incident_target_id = @incident_target_id")
		args["incident_target_id"] = filter.IncidentTargetID
	}

	if filter.IncidentCauseID != 0 {
		filters = append(filters, "incident_cause_id = @incident_cause_id")
		args["incident_cause_id"] = filter.IncidentCauseID
	}

	if filter.StartingDate != "" {
		filters = append(filters, "date >= @starting_date")
		args["starting_date"] = filter.StartingDate
	}

	if filter.EndingDate != "" {
		filters = append(filters, "date <= @ending_date")
		args["ending_date"] = filter.EndingDate
	}

	if filter.GeoBox != "" {
		filters = append(filters, "ST_Contains(ST_MakeEnvelope(%s), location)")
	}

	if filter.FullTextSearch != "" {
		filters = append(filters, "incidents.ft_searchable @@ websearch_to_tsquery(@full_text_search)")
		args["full_text_search"] = filter.FullTextSearch
	}

	if filter.Status != "" {
		filters = append(filters, "incident_status = @status")
		args["status"] = filter.Status
	}

	query := `
		WITH incidents AS (
			SELECT incidents.id,
				town_id,
				towns.geopoint::geometry as geom,
				title
			FROM incidents JOIN towns ON incidents.town_id = towns.id
	`
	if len(filters) > 0 {
		query += " WHERE " + strings.Join(filters, " AND ")
	}

	query += `			
		)
		SELECT json_build_object(
    		'type', 'FeatureCollection',
    		'features', coalesce(json_agg(ST_AsGeoJSON(incidents.*)::json), '[]')
		) FROM incidents;
	`

	row := database.Get().QueryRow(ctx, query, args)

	res := []byte{}
	if err := row.Scan(&res); err != nil {
		return nil, fmt.Errorf("Failed to query incident types: %w", err)
	}

	return res, nil
}
