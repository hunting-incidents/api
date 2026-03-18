package incidents

import (
	"context"
	"fmt"
	"strings"

	"github.com/hunting-incidents/api/apperrors"
	"github.com/hunting-incidents/api/database"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	ListIncidents(ctx context.Context, filter ListIncidentsFilter) (res []Incident, total int, err error)
	ListIncidentsGeoJSON(ctx context.Context, filter GeoJSONIncidentsFilter) (data []byte, err error)
	GetIncident(ctx context.Context, id int) (incident *Incident, err error)
}

type incidentRepository struct {
}

func NewRepository() Repository {
	return &incidentRepository{}
}

// buildBaseFilters creates the common WHERE clauses and arguments for incident filtering
func buildBaseFilters(base BaseIncidentFilter) ([]string, pgx.NamedArgs) {
	filters := []string{}
	args := pgx.NamedArgs{}

	if base.IncidentType != "" {
		filters = append(filters, "incident_type = @incident_type")
		args["incident_type"] = base.IncidentType
	}

	if base.IncidentTarget != "" {
		filters = append(filters, "incident_target = @incident_target")
		args["incident_target"] = base.IncidentTarget
	}

	if base.IncidentCause != "" {
		filters = append(filters, "incident_cause = @incident_cause")
		args["incident_cause"] = base.IncidentCause
	}

	if base.StartingDate != "" {
		filters = append(filters, "date >= @starting_date")
		args["starting_date"] = base.StartingDate
	}

	if base.EndingDate != "" {
		filters = append(filters, "date <= @ending_date")
		args["ending_date"] = base.EndingDate
	}

	if base.FullTextSearch != "" {
		filters = append(filters, "incidents.ft_searchable @@ websearch_to_tsquery(@full_text_search)")
		args["full_text_search"] = base.FullTextSearch
	}

	if base.Status != "" {
		filters = append(filters, "incident_status = @status")
		args["status"] = base.Status
	}

	return filters, args
}

func (r *incidentRepository) ListIncidents(ctx context.Context, filter ListIncidentsFilter) ([]Incident, int, error) {

	filters, args := buildBaseFilters(filter.BaseIncidentFilter)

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
		incident_type,
		incident_target,
		incident_cause,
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

	// Add paging support
	if filter.Order != "" {
		query += " ORDER BY " + filter.Order
	}

	if filter.PageSize > 0 {
		query += " LIMIT @page_size"
		args["page_size"] = filter.PageSize

		if filter.Page > 0 {
			offset := (filter.Page - 1) * filter.PageSize
			query += " OFFSET @offset"
			args["offset"] = offset
		}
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
		&current.IncidentType,
		&current.IncidentTarget,
		&current.IncidentCause,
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
	filter GeoJSONIncidentsFilter,
) (data []byte, err error) {

	filters, args := buildBaseFilters(filter.BaseIncidentFilter)

	// Add geo-specific filtering
	if filter.GeoBox != "" {
		// Parse GeoBox format: "minX,minY,maxX,maxY"
		filters = append(filters, "ST_Contains(ST_MakeEnvelope(%s), location)")
		// Note: This needs proper parsing and parameterization of the GeoBox
		// For now, keeping the existing placeholder behavior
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

func (r *incidentRepository) GetIncident(ctx context.Context, id int) (*Incident, error) {
	query := `SELECT 
		id,
		incident_type,
		incident_target,
		incident_cause,
		date,
		town_id,
		title,
		description,
		created_at,
		updated_at,
		deleted_at,
		incident_status
	FROM incidents
	WHERE id = @id`

	args := pgx.NamedArgs{"id": id}

	var incident Incident
	err := database.Get().QueryRow(ctx, query, args).Scan(
		&incident.ID,
		&incident.IncidentType,
		&incident.IncidentTarget,
		&incident.IncidentCause,
		&incident.Date,
		&incident.TownID,
		&incident.Title,
		&incident.Description,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&incident.DeletedAt,
		&incident.IncidentStatus,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to query incident: %w", err)
	}

	return &incident, nil
}
