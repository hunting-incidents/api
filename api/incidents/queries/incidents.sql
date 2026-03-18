-- name: CountIncidents :one
SELECT COUNT(*)
FROM incidents
WHERE (
        sqlc.narg('incident_type')::incident_type IS NULL
        OR incident_type = sqlc.narg('incident_type')
    )
    AND (
        sqlc.narg('incident_target')::incident_target IS NULL
        OR incident_target = sqlc.narg('incident_target')
    )
    AND (
        sqlc.narg('incident_cause')::incident_cause IS NULL
        OR incident_cause = sqlc.narg('incident_cause')
    )
    AND (
        sqlc.narg('starting_date')::timestamptz IS NULL
        OR date >= sqlc.narg('starting_date')
    )
    AND (
        sqlc.narg('ending_date')::timestamptz IS NULL
        OR date <= sqlc.narg('ending_date')
    )
    AND (
        sqlc.narg('full_text_search')::text IS NULL
        OR ft_searchable @@ websearch_to_tsquery(sqlc.narg('full_text_search'))
    )
    AND (
        sqlc.narg('status')::incident_status IS NULL
        OR incident_status = sqlc.narg('status')
    );

-- name: ListIncidents :many
SELECT id,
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
WHERE (
        sqlc.narg('incident_type')::incident_type IS NULL
        OR incident_type = sqlc.narg('incident_type')
    )
    AND (
        sqlc.narg('incident_target')::incident_target IS NULL
        OR incident_target = sqlc.narg('incident_target')
    )
    AND (
        sqlc.narg('incident_cause')::incident_cause IS NULL
        OR incident_cause = sqlc.narg('incident_cause')
    )
    AND (
        sqlc.narg('starting_date')::timestamptz IS NULL
        OR date >= sqlc.narg('starting_date')
    )
    AND (
        sqlc.narg('ending_date')::timestamptz IS NULL
        OR date <= sqlc.narg('ending_date')
    )
    AND (
        sqlc.narg('full_text_search')::text IS NULL
        OR ft_searchable @@ websearch_to_tsquery(sqlc.narg('full_text_search'))
    )
    AND (
        sqlc.narg('status')::incident_status IS NULL
        OR incident_status = sqlc.narg('status')
    )
ORDER BY id
LIMIT sqlc.narg('page_size') OFFSET sqlc.narg('offset');

-- name: GetIncident :one
SELECT id,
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
WHERE id = sqlc.arg('id');

-- name: ListIncidentsGeoJSON :one
WITH incidents AS (
    SELECT incidents.id,
        incidents.town_id,
        towns.geopoint::geometry AS geom,
        incidents.title
    FROM incidents
        JOIN towns ON incidents.town_id = towns.id
    WHERE (
            sqlc.narg('incident_type')::incident_type IS NULL
            OR incidents.incident_type = sqlc.narg('incident_type')
        )
        AND (
            sqlc.narg('incident_target')::incident_target IS NULL
            OR incidents.incident_target = sqlc.narg('incident_target')
        )
        AND (
            sqlc.narg('incident_cause')::incident_cause IS NULL
            OR incidents.incident_cause = sqlc.narg('incident_cause')
        )
        AND (
            sqlc.narg('starting_date')::timestamptz IS NULL
            OR incidents.date >= sqlc.narg('starting_date')
        )
        AND (
            sqlc.narg('ending_date')::timestamptz IS NULL
            OR incidents.date <= sqlc.narg('ending_date')
        )
        AND (
            sqlc.narg('full_text_search')::text IS NULL
            OR incidents.ft_searchable @@ websearch_to_tsquery(sqlc.narg('full_text_search'))
        )
        AND (
            sqlc.narg('status')::incident_status IS NULL
            OR incidents.incident_status = sqlc.narg('status')
        )
)
SELECT json_build_object(
        'type',
        'FeatureCollection',
        'features',
        coalesce(json_agg(ST_AsGeoJSON(incidents.*)::json), '[]')
    )
FROM incidents;