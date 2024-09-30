# Huntin-incident API

This repository contains the API for hunting incident project.

## Database migration

### golang-migrate

Database migration files use [golang-migrate](https://github.com/golang-migrate/migrate). This tools allow:
- migration from source code
- manual migration

### Migration files

Database migration files are located in [./database/migrations](./database/migrations).

To create a new migration version, run `migrate create -ext sql -dir database/migrations -seq <migration_name>`.

### Dirty migration version

When a migraiton fail, the version number will be updated and the `dirty` flag set to true. Consecutive migration will fail until a migration is run using the `-force` flag or the `dirty` flag is set to false un database

### Best practice

To preserve data intergrity, here are a set of rule one should follow:
- new database version **should** stay backward compatible (don't delete column, change types, etc)
- new database version **must** keep existing data
- migration script **should** be run in transaction. This ensure that either all or no change are performed
- migration down **must** return to previous state

## Town data

If you need to load towns data, clone the [doc repository](https://github.com/hunting-incidents/documentation), then run the following command to copy town data to database:

```sh
psql -h localhost -p 5432 -d postgres -U postgres \
    -c "\copy towns from PROGRAM 'doc/database/processed_town.csv' with delimiter as ',' CSV HEADER"
```