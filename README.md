# Go Chi Student API Workshop

REST API for student records — Go, chi router, Postgres.

## Setup

Copy env template and adjust if needed:

```bash
cp .env.example .env
```

## Run

```bash
docker compose up -d --build
```

Starts:

- `api` — http://localhost:8080
- `postgres` — localhost:5432 (schema auto-created from `db/init/` on first run)
- `pgadmin` — http://localhost:5050 (login: `PGADMIN_DEFAULT_EMAIL` / `PGADMIN_DEFAULT_PASSWORD` from `.env`)

Or locally (needs Postgres reachable via `DATABASE_URL` env var):

```bash
go mod tidy
go run ./cmd/api
```

## Endpoints

| Method | Path            | Description        |
|--------|-----------------|---------------------|
| GET    | /status         | health check        |
| GET    | /students       | list all students   |
| GET    | /students/{id}  | get one student     |
| POST   | /students       | create student      |
| PUT    | /students/{id}  | update student      |
| DELETE | /students/{id}  | delete student      |

Student body:

```json
{ "name": "Carol", "department": "ME", "cgpa": 9.1 }
```

Postman collection: `postman_collection.json` (import into Postman, set `baseUrl` var).

## Project layout

```
cmd/api/            entrypoint, DB connect
internal/model/      Student struct
internal/repository/ StudentRepository interface + Postgres impl
internal/service/    business logic
internal/handler/    HTTP handlers
internal/router/     route wiring
db/init/             SQL run on first Postgres init
```
