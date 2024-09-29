

build:
	docker build -t hunting-incident

up:
	docker compose up --build api

down:
	docker compose down

.PHONY: build up down