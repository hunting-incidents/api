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
    geopoint GEOGRAPHY(POINT, 4326)
);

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

CREATE TABLE IF NOT EXISTS incident_status (
    id SERIAL PRIMARY KEY,
    label TEXT NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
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
    incident_status_id BIGINT REFERENCES incident_status(id) ON DELETE RESTRICT NOT NULL
);

CREATE TABLE IF NOT EXISTS incident_sources (
    id SERIAL PRIMARY KEY,
    incident_id BIGINT REFERENCES incidents(id) ON DELETE CASCADE NOT NULL,
    description TEXT,
    source TEXT
);

CREATE TABLE IF NOT EXISTS incident_history (
    id SERIAL PRIMARY KEY,
    incident_id BIGINT REFERENCES incidents(id) ON DELETE CASCADE NOT NULL,
    user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

COMMIT;