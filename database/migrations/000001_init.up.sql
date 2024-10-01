-- Run in transaction
BEGIN;

--
-- Create user related tables
--

CREATE TABLE IF NOT EXISTS roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE IF NOT EXISTS user_history (
    id SERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users_roles (
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE NOT NULL
);

CREATE INDEX IF NOT EXISTS users_roles_user_id_index ON users_roles (user_id);

CREATE INDEX IF NOT EXISTS users_roles_role_id_index ON users_roles (role_id);

--
-- Add town table
--

CREATE TABLE IF NOT EXISTS towns (
    id SERIAL PRIMARY KEY,
    insee_code VARCHAR(5) NOT NULL,
    town_name TEXT NOT NULL,
    zip_code VARCHAR(5) NOT NULL,
    routing_label TEXT,
    line_5 TEXT,
    geopoint GEOGRAPHY(POINT, 4326),
    -- See https://www.postgresql.org/docs/current/textsearch-tables.html#TEXTSEARCH-TABLES-INDEX
    ft_searchable tsvector GENERATED ALWAYS AS (
        to_tsvector(
            'french',
            zip_code || ' ' || town_name || ' ' || routing_label || ' ' || line_5
        )
    ) STORED
);

CREATE INDEX IF NOT EXISTS towns_zip_code_index ON towns (zip_code);

CREATE INDEX IF NOT EXISTS towns_geo_index ON towns USING GIST (geopoint);

CREATE INDEX IF NOT EXISTS towns_full_text_index ON towns USING GIN (ft_searchable);

--
-- Create incident related tables
--

CREATE TABLE IF NOT EXISTS incident_types (
    id SERIAL PRIMARY KEY,
    label TEXT NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS incident_targets (
    id SERIAL PRIMARY KEY,
    label TEXT NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS incident_causes (
    id SERIAL PRIMARY KEY,
    label TEXT NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TYPE incident_status_enum AS ENUM (
    'Pending',
    'Verified',
    'Not_verifiable',
    'Rejected'
);

CREATE TABLE IF NOT EXISTS incidents (
    id SERIAL PRIMARY KEY,
    incident_type_id BIGINT REFERENCES incident_types(id) ON DELETE RESTRICT NOT NULL,
    incident_target_id BIGINT REFERENCES incident_targets(id) ON DELETE RESTRICT NOT NULL,
    incident_cause_id BIGINT REFERENCES incident_causes(id) ON DELETE RESTRICT NOT NULL,
    date TIMESTAMP WITH TIME ZONE NOT NULL,
    town_id BIGINT REFERENCES towns(id) ON DELETE RESTRICT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    incident_status incident_status_enum NOT NULL DEFAULT 'Pending',
    ft_searchable tsvector GENERATED ALWAYS AS (
        to_tsvector(
            'french',
            title || ' ' || description
        )
    ) STORED
);

CREATE INDEX IF NOT EXISTS incidents_incident_type_id_index ON incidents (incident_type_id);

CREATE INDEX IF NOT EXISTS incidents_incident_target_id_index ON incidents (incident_target_id);

CREATE INDEX IF NOT EXISTS incidents_incident_cause_id_index ON incidents (incident_cause_id);

CREATE INDEX IF NOT EXISTS incidents_date_index ON incidents (date);

CREATE INDEX IF NOT EXISTS incidents_status_index ON incidents (incident_status);

CREATE INDEX IF NOT EXISTS incidents_full_text_index ON incidents USING GIN (ft_searchable);

CREATE TABLE IF NOT EXISTS incident_sources (
    id SERIAL PRIMARY KEY,
    incident_id BIGINT REFERENCES incidents(id) ON DELETE CASCADE NOT NULL,
    description TEXT,
    source TEXT
);

CREATE INDEX IF NOT EXISTS incident_sources_incident_id_index ON incident_sources (incident_id);

CREATE TABLE IF NOT EXISTS incident_history (
    id SERIAL PRIMARY KEY,
    incident_id BIGINT REFERENCES incidents(id) ON DELETE CASCADE NOT NULL,
    user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

COMMIT;