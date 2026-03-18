-- atlas:import incidents.sql
-- atlas:import users.sql

-- create "incident_history" table
CREATE TABLE "incident_history" (
  "id" serial NOT NULL,
  "incident_id" bigint NOT NULL,
  "user_id" bigint NOT NULL,
  "description" text NULL,
  "created_at" timestamptz NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "incident_history_incident_id_fkey" FOREIGN KEY ("incident_id") REFERENCES "incidents" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "incident_history_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
