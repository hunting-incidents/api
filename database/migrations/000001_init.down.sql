-- Run in transaction
BEGIN;

DROP TABLE IF EXISTS incident_history CASCADE;
DROP TABLE IF EXISTS incident_sources CASCADE;
DROP TABLE IF EXISTS incidents CASCADE;

DROP TYPE IF EXISTS incident_status_enum;
DROP TYPE IF EXISTS incident_causes_enum;
DROP TYPE IF EXISTS incident_targets_enum;
DROP TYPE IF EXISTS incident_types_enum;

DROP TABLE IF EXISTS towns CASCADE;

DROP TABLE IF EXISTS users_rights CASCADE;
DROP TABLE IF EXISTS user_history CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS rights CASCADE;

COMMIT;