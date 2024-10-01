

build:
	docker build -t hunting-incident

up:
	docker compose up --build api

down:
	docker compose down

clear-db-data:
	docker volume rm hunting_incidents_postgres

.PHONY: build up down