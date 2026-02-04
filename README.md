# REST API

A Go REST API with MySQL database, containerized with Docker.

## Project Structure

```
├── .github/              # Github action pipelines
├── backend/              # Go backend application
│   ├── cmd/api/          # Application entrypoint
│   ├── internal/         # Internal packages
│   │   ├── app/          # Application logic (handlers, routes, middleware)
│   │   ├── configs/      # Configuration
│   │   ├── db/           # Database connection and migrations
│   │   └── utils/        # Utility functions
│   ├── Dockerfile        # Backend Docker configuration
│   └── air.toml          # Air live-reload
├── frontend/             # Frontend application
├── postman/              # Exported API collections
├── docker-compose.yml    # Docker services configuration
└── Makefile              # Build and run commands
```

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)
- Make (optional, for using Makefile commands)

## Getting Started

### 1. Environment Setup

Copy the example environment file and configure your variables:

```bash
cp backend/.env.example backend/.env
```

Edit `.env` with your preferred settings if needed.

### 2. Start the Application

#### Using Make (Recommended)

```bash
# Build and start all services
make start

# Or build and run separately
make build
make up

# Stop services
make down

# Stop and remove volumes
make clean

# Run test
make test
```

#### Using Docker Compose Directly

```bash
# Build and start
docker-compose up -d --build

# Stop
docker-compose down
```

## Services

| Service    | URL                   | Description          |
| ---------- | --------------------- | -------------------- |
| API        | http://localhost:8080 | Go REST API          |
| MySQL      | localhost:3306        | MySQL Database       |
| phpMyAdmin | http://localhost:8081 | Database Admin Panel |

## Postman Collection

The Postman collection and environment files for testing the API are located at:

```
postman/
├── Pierreet Vacances (Test).postman_collection.json    # API collection
└── *.postman_environment.json                           # Environment files
```
