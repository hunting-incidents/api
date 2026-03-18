# Database Schema

PostgreSQL database for the Hunting Incidents API.
PostGIS extension is required for geographic columns (`GEOGRAPHY`).
French full-text search (`french` dictionary) is used for `tsvector` generated columns.

---

## Enum Types

### `incident_type`
Nature or severity of the incident.

| Value         | Description                      |
| ------------- | -------------------------------- |
| `MENACE`      | Threat without physical harm     |
| `INJURY`      | Physical injury                  |
| `DEATH`       | Fatal incident                   |
| `DESTRUCTION` | Property or environmental damage |
| `OTHER`       | Any other type not listed above  |

### `incident_target`
Who or what was affected.

| Value                | Description           |
| -------------------- | --------------------- |
| `HUNTER`             | The hunter themselves |
| `HUMAN`              | A non-hunter person   |
| `PET`                | Domestic pet          |
| `LIVESTOCK`          | Farm animal           |
| `PROTECTED_WILDLIFE` | Protected wild animal |
| `BUILDING`           | Structure or building |
| `VEHICLE`            | Vehicle               |

### `incident_cause`
Root cause attributed to the incident.

| Value                    | Description                         |
| ------------------------ | ----------------------------------- |
| `UNKNOWN`                | Cause has not been determined       |
| `ALCOHOL`                | Alcohol impairment                  |
| `DRUGS`                  | Drug impairment                     |
| `OLD_AGE`                | Age-related impairment              |
| `INEXPERIENCE`           | Lack of experience                  |
| `SAFETY_RULES_VIOLATION` | Deliberate or accidental rule break |
| `MISHANDLING`            | Improper handling of equipment      |
| `OTHER`                  | Any other cause                     |

### `incident_status`
Verification / moderation status of an incident record.

| Value            | Description                          |
| ---------------- | ------------------------------------ |
| `PENDING`        | Submitted, awaiting review (default) |
| `VERIFIED`       | Confirmed by a moderator             |
| `NOT_VERIFIABLE` | Cannot be confirmed or denied        |
| `REJECTED`       | Dismissed as invalid or duplicate    |

---

## Tables

### `rights`
Defines the set of permissions that can be assigned to users.

| Column | Type           | Constraints      | Description                                          |
| ------ | -------------- | ---------------- | ---------------------------------------------------- |
| `id`   | `SERIAL`       | PRIMARY KEY      | Auto-incremented ID                                  |
| `name` | `VARCHAR(255)` | NOT NULL, UNIQUE | Unique right name (e.g. `admin`, `event_management`) |

---

### `users`
Application user accounts. Authentication is handled externally (magic-link email flow).

| Column       | Type           | Constraints      | Description                   |
| ------------ | -------------- | ---------------- | ----------------------------- |
| `id`         | `SERIAL`       | PRIMARY KEY      | Auto-incremented ID           |
| `username`   | `VARCHAR(255)` | NOT NULL, UNIQUE | Unique username               |
| `email`      | `VARCHAR(255)` | NOT NULL, UNIQUE | Unique email address          |
| `created_at` | `TIMESTAMPTZ`  | DEFAULT NOW()    | Record creation timestamp     |
| `updated_at` | `TIMESTAMPTZ`  | nullable         | Last profile update timestamp |
| `deleted_at` | `TIMESTAMPTZ`  | nullable         | Soft-deletion timestamp       |

---

### `user_history`
Audit log for user-level events (login, logout, profile changes, etc.).

| Column        | Type          | Constraints                                  | Description                             |
| ------------- | ------------- | -------------------------------------------- | --------------------------------------- |
| `id`          | `SERIAL`      | PRIMARY KEY                                  | Auto-incremented ID                     |
| `user_id`     | `BIGINT`      | NOT NULL, FK → `users(id)` ON DELETE CASCADE | Owner of the history entry              |
| `description` | `TEXT`        | nullable                                     | Human-readable description of the event |
| `created_at`  | `TIMESTAMPTZ` | DEFAULT NOW()                                | Timestamp of the event                  |

---

### `users_rights`
Many-to-many join table linking users to their assigned rights.

| Column     | Type     | Constraints                                   | Description        |
| ---------- | -------- | --------------------------------------------- | ------------------ |
| `user_id`  | `BIGINT` | NOT NULL, FK → `users(id)` ON DELETE CASCADE  | Reference to user  |
| `right_id` | `BIGINT` | NOT NULL, FK → `rights(id)` ON DELETE CASCADE | Reference to right |

**Indexes**
- `users_rights_user_id_index` on `user_id`
- `users_rights_right_id_index` on `right_id`

---

### `towns`
French municipality reference data used to geocode incidents.
Populated from the French official address database (Base Adresse Nationale).

| Column          | Type                    | Constraints | Description                                                                          |
| --------------- | ----------------------- | ----------- | ------------------------------------------------------------------------------------ |
| `id`            | `SERIAL`                | PRIMARY KEY | Auto-incremented ID                                                                  |
| `insee_code`    | `VARCHAR(5)`            | NOT NULL    | INSEE municipality code (5 digits)                                                   |
| `town_name`     | `TEXT`                  | NOT NULL    | Official town name                                                                   |
| `zip_code`      | `VARCHAR(5)`            | NOT NULL    | Postal code                                                                          |
| `routing_label` | `TEXT`                  | nullable    | Routing / simplified label                                                           |
| `line_5`        | `TEXT`                  | nullable    | Address line 5 (complement)                                                          |
| `geopoint`      | `GEOGRAPHY(POINT,4326)` | nullable    | Geographic coordinates of the town centroid (WGS84 / EPSG:4326)                      |
| `ft_searchable` | `tsvector` GENERATED    | STORED      | Full-text search vector combining `zip_code`, `town_name`, `routing_label`, `line_5` |

**Indexes**
- `towns_zip_code_index` on `zip_code`
- `towns_geo_index` (GiST) on `geopoint` — spatial queries
- `towns_full_text_index` (GIN) on `ft_searchable` — full-text search

---

### `incidents`
Core table recording each hunting incident.

| Column            | Type                 | Constraints                                   | Description                                                          |
| ----------------- | -------------------- | --------------------------------------------- | -------------------------------------------------------------------- |
| `id`              | `SERIAL`             | PRIMARY KEY                                   | Auto-incremented ID                                                  |
| `incident_type`   | `incident_type`      | NOT NULL                                      | Nature of the incident (enum)                                        |
| `incident_target` | `incident_target`    | NOT NULL                                      | Who or what was affected (enum)                                      |
| `incident_cause`  | `incident_cause`     | NOT NULL                                      | Root cause (enum)                                                    |
| `date`            | `TIMESTAMPTZ`        | NOT NULL                                      | Date and time the incident occurred                                  |
| `town_id`         | `BIGINT`             | NOT NULL, FK → `towns(id)` ON DELETE RESTRICT | Location of the incident                                             |
| `title`           | `TEXT`               | NOT NULL                                      | Short title                                                          |
| `description`     | `TEXT`               | NOT NULL                                      | Full description                                                     |
| `created_at`      | `TIMESTAMPTZ`        | DEFAULT NOW()                                 | Record creation timestamp                                            |
| `updated_at`      | `TIMESTAMPTZ`        | nullable                                      | Last update timestamp                                                |
| `deleted_at`      | `TIMESTAMPTZ`        | nullable                                      | Soft-deletion timestamp                                              |
| `incident_status` | `incident_status`    | NOT NULL, DEFAULT `PENDING`                   | Moderation status (enum)                                             |
| `ft_searchable`   | `tsvector` GENERATED | STORED                                        | Full-text search vector combining `title` and `description` (French) |

**Indexes**
- `incidents_date_index` on `date`
- `incidents_status_index` on `incident_status`
- `incidents_full_text_index` (GIN) on `ft_searchable`
- `incidents_incident_type_index` on `incident_type`
- `incidents_incident_target_index` on `incident_target`
- `incidents_incident_cause_index` on `incident_cause`

**Notes**
- `town_id` uses `ON DELETE RESTRICT` to prevent removing a town that still has incidents.
- `deleted_at` implements soft deletion; records are never physically removed.

---

### `incident_sources`
External references (URLs, press articles, official reports) attached to an incident.

| Column        | Type     | Constraints                                      | Description                     |
| ------------- | -------- | ------------------------------------------------ | ------------------------------- |
| `id`          | `SERIAL` | PRIMARY KEY                                      | Auto-incremented ID             |
| `incident_id` | `BIGINT` | NOT NULL, FK → `incidents(id)` ON DELETE CASCADE | Owning incident                 |
| `description` | `TEXT`   | nullable                                         | Short description of the source |
| `source`      | `TEXT`   | nullable                                         | URL or citation of the source   |

**Indexes**
- `incident_sources_incident_id_index` on `incident_id`

---

### `incident_history`
Audit log for moderator actions performed on an incident (status changes, edits, deletions, etc.).

| Column        | Type          | Constraints                                      | Description                                        |
| ------------- | ------------- | ------------------------------------------------ | -------------------------------------------------- |
| `id`          | `SERIAL`      | PRIMARY KEY                                      | Auto-incremented ID                                |
| `incident_id` | `BIGINT`      | NOT NULL, FK → `incidents(id)` ON DELETE CASCADE | Incident concerned by the action                   |
| `user_id`     | `BIGINT`      | NOT NULL, FK → `users(id)` ON DELETE RESTRICT    | Moderator who performed the action                 |
| `description` | `TEXT`        | nullable                                         | Human-readable description of the action performed |
| `created_at`  | `TIMESTAMPTZ` | DEFAULT NOW()                                    | Timestamp of the action                            |

**Notes**
- `user_id` uses `ON DELETE RESTRICT` to preserve audit integrity; users cannot be deleted if they have history entries.

---

## Entity Relationship Diagram

```
rights ◄────────────── users_rights ──────────────► users
                                                       │
                                                  user_history

towns ◄──────────────── incidents ──────────────────► incident_sources
                            │
                       incident_history ───────────── users
```

## Migration Files

| File                           | Description                                   |
| ------------------------------ | --------------------------------------------- |
| `000001_init.up.sql`           | Creates all tables, enum types, and indexes   |
| `000001_init.down.sql`         | Drops all tables and enum types               |
| `000002_initial_data.up.sql`   | Seeds initial `rights` and default admin user |
| `000002_initial_data.down.sql` | Removes seeded data                           |
