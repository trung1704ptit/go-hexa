# go-hexa

A Go REST API skeleton organized as **hexagonal architecture** (ports and adapters): domain and application logic stay independent from HTTP, PostgreSQL, and Redis. Use it as a template for services where you want clear boundaries, testable use cases, and swappable infrastructure.

**Stack:** Go 1.26, [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io/) / PostgreSQL, SQL migrations via [golang-migrate](https://github.com/golang-migrate/migrate), [Redis](https://github.com/redis/go-redis), [swag](https://github.com/swaggo/swag) / [gin-swagger](https://github.com/swaggo/gin-swagger) for OpenAPI, optional [Air](https://github.com/air-verse/air) for live reload.

---

## Architecture

Overview of **ports and adapters**: the **core** (domain, application, ports) sits inside the hexagon; **driving** adapters (HTTP) call inward; **driven** adapters (PostgreSQL, Redis) implement port interfaces.

![Hexagonal architecture: core in the center, HTTP as driving adapter, PostgreSQL and Redis as driven adapters](docs/images/hexagonal-architecture.png)

Dependencies point **inward**:

| Layer | Role |
|-------|------|
| **Domain** (`internal/domain`) | Entities and core types; no imports from outer layers. |
| **Ports** (`internal/ports`) | Interfaces (repositories, cache, errors) that **application** depends on; adapters implement these. |
| **Application** (`internal/application/<feature>`) | Use cases and orchestration; talks to domain + ports only. |
| **Adapters** (`internal/adapters`) | Concrete implementations: HTTP (handlers, routes, DTOs), PostgreSQL, Redis. |
| **Composition root** (`cmd/api`) | Wires adapters to application use cases and starts the HTTP server. |

HTTP maps requests to handlers, handlers use DTOs and call application use cases; use cases call repositories through port interfaces; Postgres (and Redis where used) implement those interfaces.

```
Clients → HTTP adapter → Application → Ports ← Adapters (Postgres, Redis, …)
                     Domain ↑ (used by application)
```

---

## Project structure

```
go-hexa/
├── docs/                 # OpenAPI: generated docs.go, swagger.json / .yaml; images/ for diagrams
├── cmd/api/              # API entrypoint: wiring, @title metadata for swag, `_` import of docs
├── config/               # Environment-based configuration
├── internal/
│   ├── app/              # Bootstrap/wiring runtime (composition root internals)
│   ├── domain/           # Domain models
│   ├── ports/            # Repository / cache interfaces + shared errors
│   ├── application/      # Feature packages (e.g. user) — *Usecase types and use-case methods
│   └── adapters/
│       ├── http/         # Router, middleware, handlers, DTOs, routes
│       ├── db/postgres/
│       └── cache/redis/
├── pkg/                  # Small shared helpers (logger, httputil)
├── scripts/              # new-feature.sh — vertical-slice scaffolding
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── .env.example
```

---

## Prerequisites

- **Go** 1.26+ (toolchain `go1.26.2` in `go.mod`; install from [go.dev/dl](https://go.dev/dl/))
- For local DB/Redis without running the API in Docker: **Docker** (or install PostgreSQL and Redis yourself and match `.env.example`)
- Optional: **golang-migrate** (`migrate`), **golangci-lint**, **Air** for `make dev`

Copy environment file and adjust if needed:

```bash
cp .env.example .env
```

---

## Make commands

Run `make help` for the short list. Common targets:

| Target | Description |
|--------|-------------|
| `make build` | Build the API binary to `bin/api`. |
| `make run` | Build (if needed) and run `./bin/api` with `RUN_ENV` (HTTP, Postgres, Redis defaults for localhost). |
| `make dev` | Run with Air hot reload (`make install-air` first). |
| `make test` | `go test ./...` with race detector and coverage. |
| `make fmt` | `gofmt` + `go fmt`. |
| `make tidy` | `go mod tidy`. |
| `make lint` | `golangci-lint run` (tool must be installed). |
| `make migrate-up` | Apply SQL migrations from `migrations/` using `golang-migrate` CLI. |
| `make migrate-down` | Roll back one migration step using `golang-migrate` CLI. |
| `make docker-up` | Start **postgres** and **redis** in the background (`docker compose up -d postgres redis`). |
| `make docker-down` | `docker compose down`. |
| `make docker-build` | Build the **api** image (`docker compose build api`). |
| `make clean` | Remove `bin/`. |
| `make feature name=<snake_case>` | Scaffold a new vertical slice (domain, ports, app, postgres repo, DTO, handler, routes) and patch `routes.go` / `internal/app/bootstrap.go`. Example: `make feature name=payment`. |
| `make swagger-gen` | Regenerate `docs/` from swag comments (`docs.go`, `swagger.json`, `swagger.yaml`). Run after changing API annotations. |

**Typical local flow:** `make docker-up` → `make migrate-up` → `make run`.

---

## API documentation (Swagger)

Interactive **Swagger UI** is served by the app at:

- [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) (default `HTTP_PORT`)

The spec is **OpenAPI 2.0** (Swagger), generated with [swag](https://github.com/swaggo/swag) from comments on `cmd/api/main.go` (API metadata) and handlers under `internal/adapters/http/handler`. Shared request/response shapes live in `internal/adapters/http/dto`.

**Regenerate** after you change endpoints or DTOs:

```bash
make swagger-gen
```

Then rebuild (`make build` or `make run`). Commit updated files under `docs/` when the API contract changes.

For **production**, consider disabling or protecting `/swagger` (not authenticated here).

**Docker:** map host port `8080` as in `docker-compose.yml`, then open `/swagger/index.html` on that host port.

---

## Docker guidelines

### Infrastructure only (Postgres + Redis)

Useful when you run the API on the host with `make run`:

```bash
make docker-up
```

This matches the default ports and credentials in `Makefile` / `.env.example` (`localhost:5432`, `localhost:6379`, user `app`, database `app`).

### Full stack (Postgres, Redis, migrations, API)

Compose defines:

- **postgres** — PostgreSQL 16, exposed on `5432`
- **redis** — Redis 7, exposed on `6379`
- **migrate** — runs SQL scripts in `/migrations` via `golang-migrate` once Postgres is healthy, then exits
- **api** — builds from the repo `Dockerfile`, listens on `8080`, waits for **migrate** and **redis**

Bring everything up (build API image and start):

```bash
docker compose up --build
```

Or run services in the background:

```bash
docker compose up -d --build
```

The API container receives `HTTP_PORT`, Postgres, and Redis settings via `docker-compose.yml` (hosts `postgres` and `redis`, not `localhost`).

### Image notes

- **Dockerfile**: multi-stage build (Go Alpine builder → minimal Alpine runtime), `CGO_ENABLED=0`, non-root `nobody` user, exposes `8080`.
- **.dockerignore**: keeps context small so builds stay fast.

---

## Feature scaffolding

Generate a new slice (snake_case name):

```bash
make feature name=invoice_line
```

The script adds files under `internal/domain`, `internal/ports`, `internal/application/<name>`, GORM Postgres adapter, HTTP DTO/handler/routes, and extends `routes.HTTPHandlers`, route registration, and `internal/app/bootstrap.go` wiring. Run `go build ./...` afterward.

---

## License

Specify your license here if you publish the repo.
