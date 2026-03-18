-- create enum type "incident_status"
CREATE TYPE "incident_status" AS ENUM ('PENDING', 'VERIFIED', 'NOT_VERIFIABLE', 'REJECTED');
