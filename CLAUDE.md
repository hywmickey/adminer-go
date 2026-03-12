# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Adminer-Go is a Go implementation of Adminer - a compact database management tool for MySQL, PostgreSQL, SQLite, and MS SQL Server. The application serves as a single HTTP server with embedded HTML templates.

## Development Commands

```bash
# Build the application
go build -o adminer ./cmd/adminer

# Run the application (default: :8080)
go run ./cmd/adminer

# Run with custom address
go run ./cmd/adminer -addr :9000

# Run tests (no tests exist yet)
go test ./...

# Build for production
GOOS=linux GOARCH=amd64 go build -o adminer-linux ./cmd/adminer
```

## Configuration

The application can be configured via command-line flags or environment variables:

| Flag/Env | Description | Default |
|----------|-------------|---------|
| `-addr` / `SERVER_ADDR` | Server listen address | `:8080` |
| `SESSION_SECRET` | Cookie encryption secret | `change-me-in-production` |

## Architecture

### Module Structure

The Go module is named `adminer` (set in go.mod).

```
cmd/adminer/            # Main application entry point
└── main.go             # Imports all database drivers (blank imports) and starts HTTP server

pkg/
├── database/           # Database driver abstraction layer
│   ├── driver.go       # Driver interface, types (TableInfo, QueryResult, etc.)
│   ├── mysql/          # MySQL driver implementation
│   ├── pgsql/          # PostgreSQL driver implementation
│   ├── sqlite/         # SQLite driver implementation
│   └── mssql/          # MS SQL Server driver implementation
├── handlers/
│   ├── server.go       # HTTP server, routing, render functions, export logic
│   └── templates.go    # Embedded HTML templates (all .html files)
└── ui/
    └── templates/      # Source HTML templates (embedded at build time)
        ├── login.html
        ├── databases.html
        ├── tables.html
        ├── table_data.html
        ├── table_schema.html
        ├── sql.html
        ├── create_table.html
        ├── export.html
        ├── server_info.html
        ├── variables.html
        ├── process_list.html
        └── error.html

internal/
└── config/             # Configuration management
    └── config.go       # Config struct, LoadFromEnv, Default()
```

### Driver Interface

The `database.Driver` interface defines all database operations. New database drivers must:

1. Implement the `Driver` interface (see `pkg/database/driver.go`)
2. Register themselves via `database.Register(name, factory)` in an `init()` function
3. Be imported with `_ "adminer/pkg/database/yourdriver"` in `cmd/adminer/main.go`

### HTTP Routing

Routes are handled in `pkg/handlers/server.go`:

- `GET /` - Main entry point, routes based on `action` query param
  - No action: database list
  - `action=tables`: table list for selected database
  - `action=select`: table data view
  - `action=structure`: table schema view
  - `action=sql`: SQL query executor
  - `action=create`: create table form
  - `action=export`: export data form
  - `action=server`: server info
  - `action=variables`: system variables
  - `action=processlist`: process list

- `POST /connect` - Database connection
- `GET/POST /disconnect` - Disconnect from database
- `GET /api/databases` - Get database list (JSON)
- `GET /api/tables` - Get table list (JSON)
- `GET /api/table/schema` - Get table schema (JSON)
- `GET /api/table/data` - Get table data with pagination (JSON)
- `POST /api/execute` - Execute SQL (JSON)

### Session Management

The application uses HTTP cookies for session state (no server-side sessions):
- Cookies: `adminer_driver`, `adminer_server`, `adminer_username`
- Password is NOT stored in cookies
- No password field in Server struct - stored in Driver implementations

### Template System

Templates are embedded in `pkg/handlers/templates.go` as a map. The server loads them at startup via `embeddedTemplates`. Custom template functions are registered:
- `formatValue` - Format values for display (truncates long strings)
- `isBlob` - Check if column is BLOB type
- `getTypeColor` - Color coding for column types
- `add`, `subtract`, `max` - Math helpers
- `paginationRange` - Calculate page range for pagination

## Database Drivers

Currently supported:
- MySQL (github.com/go-sql-driver/mysql)
- PostgreSQL (github.com/lib/pq)
- SQLite (github.com/mattn/go-sqlite3)
- MS SQL Server (github.com/microsoft/go-mssqldb)

Each driver implements the full `Driver` interface including: connection management, schema introspection, CRUD operations, server info, process management, and export support.

## Notes

- No test files exist in the codebase yet
- Go version is 1.25.7 (future version)
- Templates are rendered server-side using Go's `html/template` package
- Pagination is handled server-side with configurable limit (default 20 rows, max 500)
- Export formats supported: SQL, CSV, JSON
