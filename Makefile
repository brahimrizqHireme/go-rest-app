.PHONY: build up down restart logs clean help env

.DEFAULT_GOAL := help

env:
	cp .env.example .env

build:
	docker compose build

up:
	docker compose up -d

start: build up

down:
	docker compose down

restart: down up

clean:
	docker compose down -v

test:
	docker compose exec api sh -c 'go test -v -coverprofile=data/coverage.out ./...'

help:
	@echo "Available commands:"
	@echo "  make env      - Copy .env.example to .env"
	@echo "  make build    - Build the Docker images"
	@echo "  make up       - Start all services"
	@echo "  make start    - Build and start all services"
	@echo "  make down     - Stop all services"
	@echo "  make restart  - Restart all services"
	@echo "  make clean    - Stop and remove containers, networks, and volumes"
	@echo "  make test     - Run tests with coverage"
	@echo "  make help     - Show this help message"
