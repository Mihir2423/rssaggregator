# RSS Aggregator

A Go-based RSS feed aggregator that fetches and stores RSS feeds with user authentication.

## Prerequisites

- Go 1.21+
- PostgreSQL database
- Environment variables configured in `.env` file

## Environment Variables

Create a `.env` file in the root directory:

```env
PORT=8080
DB_URL=postgres://username:password@localhost:5432/rssaggregator?sslmode=disable
```

## How to Run

### 1. Install Dependencies

```bash
go mod tidy
```

### 2. Set Up Database

Make sure PostgreSQL is running and the database is created. Run the SQL migrations from the `sql/schema/` directory.

### 3. Build and Run

**Option A: Build from root directory**
```bash
go build -o rssaggregator ./cmd/api
./rssaggregator
```

**Option B: Navigate to cmd/api**
```bash
cd cmd/api
go build -o ../../rssaggregator .
cd ../..
./rssaggregator
```

**Option C: Run directly (for development)**
```bash
go run ./cmd/api
```

### 4. Access the API

The server will start on `http://localhost:8080` (or your configured PORT).

## Project Flowchart

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT REQUEST                            │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                         ROUTER                                   │
│              (internal/router/router.go)                         │
│   - Sets up CORS middleware                                      │
│   - Defines all API routes (v1)                                  │
│   - Routes requests to appropriate handlers                      │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                      MIDDLEWARE LAYER                            │
│            (internal/middleware/auth.go)                         │
│   - Auth middleware validates API key from headers               │
│   - Extracts user and passes to protected handlers               │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                        HANDLERS                                  │
│         (internal/handler/*.go)                                  │
│   - UserHandler: Create/Get users, Get posts                   │
│   - FeedHandler: Create/Get RSS feeds                          │
│   - FeedFollowHandler: Follow/unfollow feeds                   │
│   - HealthHandler: Readiness check                             │
│   - ErrorHandler: Error responses                              │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                       DOMAIN MODELS                              │
│         (internal/domain/models/models.go)                       │
│   - Converts database models to API response models              │
│   - User, Feed, FeedFollow, Post structs                       │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                      DATABASE LAYER                              │
│            (internal/database/*.go)                              │
│   - sqlc-generated code (auto-generated from SQL)               │
│   - Raw database queries and models                             │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                    BACKGROUND SCRAPER                            │
│           (internal/scraper/scraper.go)                          │
│   - Runs concurrently in goroutine                              │
│   - Fetches RSS feeds periodically (every minute)               │
│   - Parses RSS XML and stores posts in database                 │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                      RSS PARSER                                  │
│              (pkg/rss/rss.go)                                    │
│   - Downloads RSS feeds from URLs                               │
│   - Parses XML into Go structs                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Folder Structure

### `cmd/api/`
**Purpose**: Application entry point  
**Contains**: `main.go` - Initializes config, database, router, and starts the server and background scraper.

### `internal/config/`
**Purpose**: Configuration management  
**Connection**: Loads environment variables (PORT, DB_URL) and provides them to main.go for server and database initialization.

### `internal/auth/`
**Purpose**: Authentication utilities  
**Connection**: Extracts API key from HTTP headers; used by middleware to authenticate requests.

### `internal/database/`
**Purpose**: Database access layer (auto-generated by sqlc)  
**Connection**: Contains SQL queries and models; used by handlers to perform CRUD operations. Handlers call these methods directly.

### `internal/domain/models/`
**Purpose**: Domain models and converters  
**Connection**: Transforms database models to API-friendly JSON models; handlers use these converters before sending responses.

### `internal/handler/`
**Purpose**: HTTP request handlers  
**Connection**: Receives requests from router, validates input, calls database methods, converts models, and sends JSON responses via response package.

### `internal/middleware/`
**Purpose**: HTTP middleware  
**Connection**: Wraps protected handlers to extract and validate API keys; passes authenticated user to handlers.

### `internal/router/`
**Purpose**: Route definitions  
**Connection**: Sets up all API endpoints, applies CORS, and wires handlers with middleware; router is mounted in main.go.

### `internal/scraper/`
**Purpose**: Background RSS feed fetching  
**Connection**: Runs independently in a goroutine, fetches feeds from database, parses RSS via pkg/rss, and stores posts via database methods.

### `pkg/response/`
**Purpose**: HTTP response helpers  
**Connection**: Utility functions used by all handlers to send consistent JSON responses and error messages.

### `pkg/rss/`
**Purpose**: RSS feed parsing  
**Connection**: HTTP client that fetches and parses RSS XML; used by scraper to process feed URLs.

### `sql/`
**Purpose**: Database schema and queries  
**Connection**: Contains SQL migrations (schema) and sqlc queries; used to generate internal/database code.

## API Endpoints

### Public Endpoints
- `GET /v1/ready` - Health check
- `GET /v1/err` - Test error response
- `POST /v1/users` - Create new user
- `GET /v1/feeds` - Get all feeds

### Protected Endpoints (requires ApiKey header)
- `GET /v1/users` - Get current user
- `POST /v1/feeds` - Create new feed
- `GET /v1/feed_follows` - Get user's feed follows
- `POST /v1/feed_follows` - Follow a feed
- `DELETE /v1/feed_follows/{feeeFollowID}` - Unfollow a feed
- `GET /v1/posts` - Get posts for user

## Authentication

Include your API key in the request header:
```
Authorization: ApiKey {your-api-key}
```

The API key is generated automatically when creating a user and returned in the response.

## Architecture Pattern

This project follows **Clean Architecture** principles:
- **Dependency Rule**: Dependencies point inward (handlers → domain → database)
- **Separation of Concerns**: Each layer has a single responsibility
- **Testability**: Handlers can be tested independently with mocked dependencies
