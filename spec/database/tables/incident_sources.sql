-- atlas:import incidents.sql

-- create "incident_sources" table
CREATE TABLE "incident_sources" (
  "id" serial NOT NULL,
  "incident_id" bigint NOT NULL,
  "description" text NULL,
  "source" text NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "incident_sources_incident_id_fkey" FOREIGN KEY ("incident_id") REFERENCES "incidents" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "incident_sources_incident_id_index" to table: "incident_sources"
CREATE INDEX "incident_sources_incident_id_index" ON "incident_sources" ("incident_id");
