# simple-go-laravel-api

Simple REST API built with [Laravel Go](https://laravel.com/go) (beta).

## Features

- Token authentication via `Token` header
- Versioned routes (`/api/v1/...`)
- Consistent JSON response format, including 404 and server errors
- Nullable columns returned as `null`

## Response format

```json
{
  "status": "error",
  "code": 403,
  "error": "Token header required, please fill in the token",
  "message": "Unauthenticated",
  "data": []
}
```

## Requirements

- Go 1.27+
- PostgreSQL (or SQLite/MySQL)

## Setup

```bash
cp .env.example .env
# isi DATABASE_URL dan API_TOKEN di .env
laravel migrate
```
## Run HTTP ONLY
```bash
npm run dev:server
```

## Run PROD

```bash
go build -o app .
./app
```

Server berjalan di `http://127.0.0.1:8000`.

## Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/ping` | No | Health check |
| GET | `/api/v1/users` | Token | List users |
| GET | `/api/v1/users/{id}` | Token | Get user by ID |

## Example

```bash
curl -H "Token: YOUR_TOKEN" http://localhost:8000/api/v1/users
```