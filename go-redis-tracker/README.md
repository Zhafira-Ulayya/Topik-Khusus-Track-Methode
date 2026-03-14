# Go Redis Tracker

A production-quality Golang REST API that integrates with **Redis** for data storage and implements an automatic **method tracking** system. Built with clean architecture principles, dependency injection, and comprehensive middleware.

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Architecture](#architecture)
3. [Folder Structure](#folder-structure)
4. [Redis Usage](#redis-usage)
5. [Method Tracking](#method-tracking)
6. [Setup Instructions](#setup-instructions)
7. [Running the Application](#running-the-application)
8. [API Documentation](#api-documentation)
9. [Example Curl Requests](#example-curl-requests)
10. [Makefile Commands](#makefile-commands)
11. [Testing](#testing)
12. [Troubleshooting](#troubleshooting)
13. [AI Generation Prompt](#ai-generation-prompt)

---

## Project Overview

**Go Redis Tracker** is a RESTful API server written in Go that demonstrates:

- **Redis integration** with connection pooling and configurable timeouts
- **Automatic HTTP request tracking** stored in Redis Streams
- **Clean Architecture** with clear separation of concerns
- **Middleware chain**: request ID, structured logging, panic recovery, and method tracking
- **Graceful shutdown** on SIGINT/SIGTERM
- **Input validation** and standardised JSON response envelopes
- **Dependency injection** throughout the application

### Tech Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.22+ |
| Router | [chi v5](https://github.com/go-chi/chi) |
| Redis Client | [go-redis v9](https://github.com/redis/go-redis) |
| UUID | [google/uuid](https://github.com/google/uuid) |
| Config | [godotenv](https://github.com/joho/godotenv) |
| Testing | [testify](https://github.com/stretchr/testify) |

---

## Architecture

The project follows **Clean Architecture** with clear dependency flow:

```
HTTP Request
    │
    ▼
┌──────────────┐
│  Middleware   │  Request ID → Logger → Recovery → Tracking
└──────┬───────┘
       │
       ▼
┌──────────────┐
│   Handlers   │  Parse request, validate, call service, write response
└──────┬───────┘
       │
       ▼
┌──────────────┐
│   Services   │  Business logic, validation orchestration
└──────┬───────┘
       │
       ▼
┌──────────────┐
│ Repositories │  Data access layer (Redis)
└──────┬───────┘
       │
       ▼
┌──────────────┐
│    Redis     │  Data store for users & tracking
└──────────────┘
```

**Dependency Rule**: Inner layers never depend on outer layers. Dependencies are injected via interfaces.

---

## Folder Structure

```
go-redis-tracker/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Environment configuration
│   ├── models/
│   │   ├── user.go              # User model + validation
│   │   ├── tracking.go          # Tracking entry model
│   │   └── response.go          # Standard JSON response envelope
│   ├── repository/
│   │   ├── user_repository.go   # Redis-backed user repository
│   │   └── tracking_repository.go # Redis Stream tracking repository
│   ├── services/
│   │   └── user_service.go      # User business logic
│   ├── handlers/
│   │   ├── user_handler.go      # User HTTP handlers
│   │   └── health_handler.go    # Health check + tracking viewer
│   ├── middleware/
│   │   ├── request_id.go        # X-Request-ID generation
│   │   ├── logger.go            # Structured request logging
│   │   ├── recovery.go          # Panic recovery
│   │   └── tracking.go          # Method tracking middleware
│   └── tracker/
│       └── tracker.go           # Async tracking recorder
├── pkg/
│   └── redis/
│       └── client.go            # Reusable Redis client factory
├── routes/
│   └── routes.go                # Route + DI wiring
├── scripts/
│   └── setup.sh                 # Bootstrap script
├── tests/
│   ├── user_service_test.go     # Service unit tests
│   └── handler_test.go          # Handler integration tests
├── .env.example                 # Environment template
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

| Directory | Purpose |
|-----------|---------|
| `cmd/` | Application entry points |
| `internal/` | Private application code (not importable by external packages) |
| `pkg/` | Shared, reusable library code |
| `routes/` | HTTP routing and dependency wiring |
| `scripts/` | Automation and setup scripts |
| `tests/` | Tests that span multiple packages |

---

## Redis Usage

Redis serves as the **only datastore** for this application:

### User Storage

| Redis Type | Key Pattern | Description |
|-----------|------------|-------------|
| `STRING` | `user:{id}` | JSON-serialised user object |
| `SET` | `users` | Set of all user IDs (for efficient GetAll) |

**Operations**: Uses Redis pipelining for atomic multi-key operations (SET + SADD for Create, DEL + SREM for Delete), and MGET for batch reads.

### Tracking Storage

| Redis Type | Key | Description |
|-----------|-----|-------------|
| `STREAM` | `tracking:requests` | Ordered stream of tracking entries |

**Why Streams?** Redis Streams provide natural ordering, unique IDs, and range queries — ideal for time-series tracking data.

### Example Stored Data

**User** (`GET user:abc123`):
```json
{
  "id": "abc123-def4-5678-ghij-klmnopqrstuv",
  "name": "Alice",
  "email": "alice@example.com",
  "created_at": "2026-01-01T10:00:00Z"
}
```

**Tracking Entry** (`XRANGE tracking:requests - +`):
```json
{
  "endpoint": "/users",
  "method": "GET",
  "status_code": 200,
  "duration_ms": 18,
  "timestamp": "2026-01-01T10:00:00Z",
  "request_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

## Method Tracking

Every HTTP request is automatically tracked by the **Tracking Middleware**:

1. The middleware wraps the response writer to capture the status code
2. After the handler completes, it calculates execution time
3. A `TrackingEntry` is built and passed to the `Tracker`
4. The Tracker records the entry **asynchronously** (in a goroutine) so it does not block the HTTP response
5. Entries are persisted to a Redis Stream (`tracking:requests`)

View recent tracking data via `GET /tracking`.

---

## Setup Instructions

### Prerequisites

- **Go** 1.22 or later – [Install Go](https://go.dev/dl/)
- **Redis** 6.0 or later

### Install Redis

**Windows** (via WSL or Chocolatey):
```bash
# Chocolatey
choco install redis-64

# Or WSL
sudo apt update && sudo apt install redis-server
sudo service redis-server start
```

**macOS** (Homebrew):
```bash
brew install redis
brew services start redis
```

**Linux** (Debian/Ubuntu):
```bash
sudo apt update
sudo apt install redis-server
sudo systemctl enable redis-server
sudo systemctl start redis-server
```

**Docker**:
```bash
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

### Project Setup

```bash
# Clone / navigate to project
cd go-redis-tracker

# Copy environment config
cp .env.example .env

# Download dependencies
go mod tidy
```

---

## Running the Application

```bash
# Development
make run
# or
go run cmd/server/main.go

# Production build
make build
./bin/go-redis-tracker
```

Expected output:
```
2026/01/01 10:00:00 connected to Redis at localhost:6379
2026/01/01 10:00:00 server starting on :8080
```

---

## API Documentation

### Endpoints

| Method | Path | Description |
|--------|------|------------|
| `GET` | `/health` | Health check (verifies Redis connectivity) |
| `GET` | `/tracking` | View recent tracked requests |
| `POST` | `/users` | Create a new user |
| `GET` | `/users` | List all users |
| `GET` | `/users/{id}` | Get user by ID |
| `DELETE` | `/users/{id}` | Delete user by ID |

### Response Format

All responses use a standardised envelope:

```json
{
  "success": true,
  "message": "operation description",
  "data": { },
  "errors": null
}
```

---

## Example Curl Requests

### Health Check
```bash
curl -s http://localhost:8080/health | jq
```

### Create User
```bash
curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "email": "alice@example.com"}' | jq
```

### Get All Users
```bash
curl -s http://localhost:8080/users | jq
```

### Get User by ID
```bash
curl -s http://localhost:8080/users/{id} | jq
```

### Delete User
```bash
curl -s -X DELETE http://localhost:8080/users/{id} | jq
```

### View Tracking Data
```bash
curl -s http://localhost:8080/tracking | jq
```

---

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make run` | Start the dev server |
| `make build` | Build production binary to `bin/` |
| `make test` | Run all tests with race detector |
| `make lint` | Run golangci-lint |
| `make clean` | Remove build artifacts |

---

## Testing

```bash
# Run all tests
make test

# Run with verbose output
go test -v -race -count=1 ./...

# Run specific test package
go test -v ./tests/...
```

### Test Coverage

| Test File | Coverage |
|-----------|---------|
| `tests/user_service_test.go` | Service layer: create, get, delete, validation errors |
| `tests/handler_test.go` | HTTP handlers: invalid JSON, validation, list users |

---

## Troubleshooting

### Redis connection refused

```
failed to connect to Redis: redis connection failed: dial tcp 127.0.0.1:6379: connect: connection refused
```

**Fix**: Ensure Redis is running:
```bash
redis-cli ping   # should return PONG
```

### Port already in use

```
server error: listen tcp :8080: bind: address already in use
```

**Fix**: Change `APP_PORT` in your `.env` file or kill the existing process.

### Module not found

```
cannot find module providing package github.com/go-redis-tracker/...
```

**Fix**: Run `go mod tidy` from the project root.

### Empty user list

Users are stored in Redis memory. If Redis was restarted without persistence enabled, data will be lost. Enable Redis persistence with:

```
# In redis.conf
save 60 1000
appendonly yes
```

---

## AI Generation Prompt

<details>
<summary>Click to expand the full generation prompt</summary>

```
You are a senior backend engineer and Golang architect.
Your task is to generate a complete production-quality Golang project 
that integrates Redis and implements method tracking.
The project must follow clean architecture principles, best practices, 
and safe coding standards.
The output must include full source code, folder structure, 
documentation, and a README.md.
-------------------------------------
GENERAL REQUIREMENTS
Language:
- Golang (latest stable version)
Main datastore:
- Redis
Use a stable Redis Go client.
The application must be structured as a REST API server.
-------------------------------------
PROJECT ARCHITECTURE
Follow a clean architecture pattern with clear separation of concerns.
Use the following structure:
cmd/
 server/
 main.go
internal/
 config/
 models/
 repository/
 services/
 handlers/
 middleware/
 tracker/
pkg/
 redis/
routes/
scripts/
tests/
Root files:
- go.mod
- go.sum
- Makefile
- .env.example
- README.md
-------------------------------------
CORE FEATURES
1. Redis Integration
- create reusable Redis client
- connection pooling
- configurable timeout
- environment configuration
Redis will be used for:
1) storing user data
2) storing method tracking logs
-------------------------------------
2. REST API
Create these endpoints:
POST /users
GET /users
GET /users/{id}
DELETE /users/{id}
User model:
id
name
email
created_at
-------------------------------------
3. Method Tracking System
Implement a middleware that tracks every HTTP request.
Each request must log:
endpoint
method
status_code
execution_time_ms
timestamp
request_id
Example log:
{
 "endpoint": "/users",
 "method": "GET",
 "status": 200,
 "duration_ms": 18,
 "timestamp": "2026-01-01T10:00:00Z"
}
Tracking data must be stored in Redis using either:
- Redis Stream
or
- Redis List
-------------------------------------
4. Middleware
Include middleware for:
- request tracking
- request ID generation
- logging
- panic recovery
-------------------------------------
5. Configuration
Use environment variables.
Provide .env.example containing:
APP_PORT=8080
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
-------------------------------------
6. Code Quality
The code must follow:
- SOLID principles
- dependency injection
- clean code naming
- proper error handling
- context timeout for Redis operations
- structured logging
- graceful shutdown
-------------------------------------
7. Security Best Practices
Implement:
- input validation
- JSON response standards
- error wrapping
- no hardcoded credentials
-------------------------------------
8. Additional Endpoint
Create health check endpoint:
GET /health
This endpoint must check Redis connectivity.
-------------------------------------
9. Makefile
Create commands:
make run
make build
make test
make lint
-------------------------------------
10. Testing
Include at least:
- unit test for service layer
- basic API handler test
-------------------------------------
OUTPUT FORMAT
Respond in this exact order:
1. Full project folder structure
2. Installation steps
3. Redis installation instructions
4. Environment configuration
5. Complete source code for each file
6. Example API requests (curl)
7. Example Redis stored data
8. How to run the server
9. README.md content
-------------------------------------
README.md REQUIREMENTS
README.md must include:
1. Project overview
2. Architecture explanation
3. Folder structure explanation
4. Redis usage explanation
5. Method tracking explanation
6. Setup instructions
7. How to run the application
8. API documentation
9. Example curl requests
10. Troubleshooting
-------------------------------------
ADDITIONAL REQUIREMENT
At the end of README.md include a section:
"AI Generation Prompt"
This section must contain the full prompt used to generate the project 
so the repository remains reproducible.
-------------------------------------
Ensure the generated code is clean, readable, modular, and production-ready.
```

</details>

---

**License**: MIT
