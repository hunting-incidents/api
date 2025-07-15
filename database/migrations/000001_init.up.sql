-- Run in transaction
BEGIN;

--
-- Create user related tables
--

CREATE TABLE IF NOT EXISTS rights (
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

CREATE TABLE IF NOT EXISTS users_rights (
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    right_id BIGINT REFERENCES rights(id) ON DELETE CASCADE NOT NULL
);

CREATE INDEX IF NOT EXISTS users_rights_user_id_index ON users_rights (user_id);

CREATE INDEX IF NOT EXISTS users_rights_right_id_index ON users_rights (right_id);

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

-- Rename and update enum types for better naming conventions
CREATE TYPE incident_type AS ENUM (
    'MENACE',
    'INJURY',
    'DEATH',
    'DESTRUCTION',
    'OTHER'
);
CREATE TYPE incident_target AS ENUM (
    'HUNTER',
    'HUMAN',
    'PET',
    'LIVESTOCK',
    'PROTECTED_WILDLIFE',
    'BUILDING',
    'VEHICLE'
);
CREATE TYPE incident_cause AS ENUM (
    'UNKNOWN',
    'ALCOHOL',
    'DRUGS',
    'OLD_AGE',
    'INEXPERIENCE',
    'SAFETY_RULES_VIOLATION',
    'MISHANDLING',
    'OTHER'
);

CREATE TYPE incident_status AS ENUM (
    'PENDING',
    'VERIFIED',
    'NOT_VERIFIABLE',
    'REJECTED'
);

CREATE TABLE IF NOT EXISTS incidents (
    id SERIAL PRIMARY KEY,
    incident_type incident_type NOT NULL,
    incident_target incident_target NOT NULL,
    incident_cause incident_cause NOT NULL,
    date TIMESTAMP WITH TIME ZONE NOT NULL,
    town_id BIGINT REFERENCES towns(id) ON DELETE RESTRICT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    incident_status incident_status NOT NULL DEFAULT 'PENDING',
    ft_searchable tsvector GENERATED ALWAYS AS (
        to_tsvector(
            'french',
            title || ' ' || description
        )
    ) STORED
);

CREATE INDEX IF NOT EXISTS incidents_date_index ON incidents (date);

CREATE INDEX IF NOT EXISTS incidents_status_index ON incidents (incident_status);

CREATE INDEX IF NOT EXISTS incidents_full_text_index ON incidents USING GIN (ft_searchable);

CREATE INDEX IF NOT EXISTS incidents_incident_type_index ON incidents (incident_type);

CREATE INDEX IF NOT EXISTS incidents_incident_target_index ON incidents (incident_target);

CREATE INDEX IF NOT EXISTS incidents_incident_cause_index ON incidents (incident_cause);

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