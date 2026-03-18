-- atlas:import towns.sql
-- atlas:import ../types/enum_incident_cause.sql
-- atlas:import ../types/enum_incident_status.sql
-- atlas:import ../types/enum_incident_target.sql
-- atlas:import ../types/enum_incident_type.sql

-- create "incidents" table
CREATE TABLE "incidents" (
  "id" serial NOT NULL,
  "incident_type" "incident_type" NOT NULL,
  "incident_target" "incident_target" NOT NULL,
  "incident_cause" "incident_cause" NOT NULL,
  "date" timestamptz NOT NULL,
  "town_id" bigint NOT NULL,
  "title" text NOT NULL,
  "description" text NOT NULL,
  "created_at" timestamptz NULL DEFAULT now(),
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "incident_status" "incident_status" NOT NULL DEFAULT 'PENDING',
  "ft_searchable" tsvector NULL GENERATED ALWAYS AS (to_tsvector('french'::regconfig, ((title || ' '::text) || description))) STORED,
  PRIMARY KEY ("id"),
  CONSTRAINT "incidents_town_id_fkey" FOREIGN KEY ("town_id") REFERENCES "towns" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- create index "incidents_date_index" to table: "incidents"
CREATE INDEX "incidents_date_index" ON "incidents" ("date");
-- create index "incidents_full_text_index" to table: "incidents"
CREATE INDEX "incidents_full_text_index" ON "incidents" USING GIN ("ft_searchable");
-- create index "incidents_incident_cause_index" to table: "incidents"
CREATE INDEX "incidents_incident_cause_index" ON "incidents" ("incident_cause");
-- create index "incidents_incident_target_index" to table: "incidents"
CREATE INDEX "incidents_incident_target_index" ON "incidents" ("incident_target");
-- create index "incidents_incident_type_index" to table: "incidents"
CREATE INDEX "incidents_incident_type_index" ON "incidents" ("incident_type");
-- create index "incidents_status_index" to table: "incidents"
CREATE INDEX "incidents_status_index" ON "incidents" ("incident_status");
