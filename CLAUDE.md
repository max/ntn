# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ntn** is a CLI for the Notion API written in Go. It provides full CRUD operations for Notion workspaces including users, pages, databases, blocks, and search functionality.

## Build & Test Commands

```bash
# Build
go build

# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/models/...
go test ./internal/client/...

# Run a single test
go test ./internal/client/... -run TestClientNew

# Update dependencies
go mod tidy
```

## Architecture

The project follows a layered architecture with Cobra for CLI commands and Viper for configuration:

```
main.go          → Entry point, calls cmd.Execute()
cmd/             → CLI commands (Cobra). Each file is a command group (users, pages, db, blocks, search, config)
internal/client/ → Notion API HTTP client. Base client.go + resource-specific files (users.go, pages.go, etc.)
internal/models/ → Data models matching Notion API structures
internal/output/ → Output formatting utilities
```

### Data Flow

1. CLI command (cmd/) parses flags and arguments
2. Creates API client via `client.New()` with token from config
3. Calls appropriate client method (e.g., `client.GetPage()`)
4. Client makes HTTP request to Notion API, deserializes response into models
5. Command formats output (JSON or table) and prints

### Configuration Priority

Environment variables (`NTN_*` prefix) → `.env` file → `~/.ntn.yaml` → command-line flags

API token is stored as `api_token` in config or `NTN_API_TOKEN` env var.

## Key Patterns

**Factory functions** for creating model instances:
- Blocks: `models.NewParagraphBlock()`, `models.NewHeading1Block()`, `models.NewCodeBlock()`
- Properties: `models.NewTitleProperty()`, `models.NewSelectProperty()`
- Filters: `models.NewPageFilter()`, `models.NewDatabaseFilter()`

**Pagination helpers** with `*All` suffix methods that handle cursor-based pagination:
- `QueryDatabaseAll()` - queries all pages
- `GetBlockChildrenAll()` - gets all children
- `GetBlockChildrenRecursive()` - recursively fetches nested blocks

**API error handling** uses custom `APIError` struct for Notion-specific errors.

## Notion API Details

- Base URL: `https://api.notion.com/v1`
- API Version: `2022-06-28`
- Auth: Bearer token in Authorization header
- HTTP Timeout: 30 seconds
