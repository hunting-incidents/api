-- create "towns" table
CREATE TABLE "towns" (
  "id" serial NOT NULL,
  "insee_code" character varying(5) NOT NULL,
  "town_name" text NOT NULL,
  "zip_code" character varying(5) NOT NULL,
  "routing_label" text NULL,
  "line_5" text NULL,
  "geopoint" geography(Point,4326) NULL,
  "ft_searchable" tsvector NULL GENERATED ALWAYS AS (to_tsvector('french'::regconfig, (((((((zip_code)::text || ' '::text) || town_name) || ' '::text) || routing_label) || ' '::text) || line_5))) STORED,
  PRIMARY KEY ("id")
);
-- create index "towns_full_text_index" to table: "towns"
CREATE INDEX "towns_full_text_index" ON "towns" USING GIN ("ft_searchable");
-- create index "towns_geo_index" to table: "towns"
CREATE INDEX "towns_geo_index" ON "towns" USING GIST ("geopoint");
-- create index "towns_zip_code_index" to table: "towns"
CREATE INDEX "towns_zip_code_index" ON "towns" ("zip_code");
