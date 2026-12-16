# Cabgen Backend

[Portuguese Version (Versão em Português)](./README.md) | [Changelog](./CHANGELOG.md)

Backend of the **CABGen** platform, developed in **Go** using the **Gin** framework.
This project is a rewrite of the original backend for the [CABGen](https://cabgen.fiocruz.br/pt) website, focusing on performance, maintainability, and code organization.

## Table of Contents

1. [Main Changes from the Previous Version](#main-changes-from-the-previous-version)
2. [Technologies](#technologies)
3. [Project Structure](#project-structure)
4. [Installation](#installation)
5. [Configuration](#configuration)
6. [Running the API](#running-the-api)
7. [Seeding](#seeding)
8. [Internationalization (i18n)](#internationalization-i18n)
9. [Response Format and HTTP Status Codes](#response-format-and-http-status-codes)
10. [Endpoints](#endpoints)
11. [Uploads Directory Organization](#uploads-directory-organization)
12. [Tests](#tests)
13. [Code Standards](#code-standards)
14. [Middlewares](#middlewares)
15. [Logs](#logs)
16. [Database](#database)
17. [Async Workers](#async-workers)

## Main Changes from the Previous Version

Compared to the legacy **Node.js/EJS + MongoDB** backend (`aureus_backend`) and the standalone **Python** pipeline script (`cabgen_pipeline`):

| Area | Previous Version (EJS / Python) | New Version (Go) |
| --- | --- | --- |
| **Architecture** | Node.js + Express + EJS monolith with routes grouped without layered separation | Decoupled **Go + Gin** REST API organized in layers (`model -> repository -> service -> handler -> route`) with DTOs, presenters, sentinel errors (`apperrors`), and manual DI |
| **Database** | MongoDB (Mongoose, without referential integrity or migrations) | **PostgreSQL (`>= 18`)** using **pgx/v5**, type-safe queries via **sqlc**, and versioned migrations with **Goose** |
| **Bioinformatics Pipeline** | Separate Python script polling MongoDB every 5 min (`schedule`), overwriting previous sample outputs and accepting FastQ pairs only | Unified in the same Go repository with **Asynq + Redis** queues (no polling), per-sample analysis history, FASTA-only (`GENOME`) support, batch creation, cancellation, tool version tracking, and user-facing error classification |
| **Auth & Security** | In-memory `express-session`, without rate limiting or auditing | Cookie-based JWT auth (`HttpOnly`) with refresh tokens, `Origin` checks, per-route rate limiting, and asynchronous audit logging |
| **Uploads** | Files stored in a shared directory | Isolated under `users/{user_id}/samples/{sample_id}/analyses/{analysis_id}/` using validated UUIDs |
| **Emails & Support** | Synchronous email sending in contact and pipeline steps | Dedicated `worker-email` via Asynq/Redis, ticket system with conversation threads via unique link, and admin direct/broadcast emails |
| **Observability & i18n** | Simple logs (`morgan` / per-sample logs) and translations inside EJS views | Structured JSON logs (`zap`) correlated by `request_id`/`task_id` and centralized i18n (`pt-BR`, `en-US`, `es-ES`) for API, pipeline errors, and emails |
| **Testing & Export** | No automated test suite | Layered unit tests, integration tests with real PostgreSQL (Testcontainers), and batch result downloads (TSV/dashboard) |

## Technologies

- [Go](https://go.dev/) `>= 1.24.0`
- [Gin](https://gin-gonic.com/)
- [PostgreSQL](https://www.postgresql.org/) `>= 18`
- [pgx](https://github.com/jackc/pgx) (driver)
- [sqlc](https://sqlc.dev/) (type-safe SQL queries)
- [Goose](https://github.com/pressly/goose) (migrations)
- [go-i18n](https://github.com/nicksnyder/go-i18n)

## Project Structure

### Folder Structure

```bash
.
├── cmd/                     # Application entry point
│   └── server/
│       └── main.go          # API initialization
├── internal/                # Internal code (non-exportable)
│   ├── apperrors/           # Application sentinel errors and error types
│   ├── auth/                # Authentication (JWT and Cookies)
│   ├── config/              # Environment variable loading
│   ├── container/           # Repository, service, and handler initialization
│   ├── db/                  # Database configuration and connection
│   ├── dtos/                # Input and filter DTOs
│   ├── email/               # Email sending and configuration
│   ├── handlers/            # Controllers (Gin) and HTTP error mapping
│   ├── logging/             # Logging configuration and control
│   ├── middlewares/         # Application middlewares
│   ├── migrations/          # SQL migrations (Goose)
│   ├── models/              # Domain entities
│   ├── pipeline/            # Sample processing
│   ├── presenters/          # HTTP *Response structs and To*Response converters
│   ├── queries/             # SQL input queries for sqlc
│   ├── queue/               # Task definitions and async workers (Redis/asynq)
│   ├── repositories/        # Database access and queries
│   ├── responses/           # HTTP response standardization
│   ├── routes/              # Routes/endpoints definition
│   ├── security/            # Password encryption and hashing
│   ├── services/            # Business logic
│   ├── sqlc/                # sqlc generated code
│   ├── testutils/           # Testing utilities
│   ├── translation/         # Internationalization (i18n)
│   ├── utils/               # Utility functions
│   └── validations/         # Input validation
├── go.mod
├── go.sum
└── README.md
```

### Code Structure

The code follows a layered architecture with dependency inversion (consumer-defined interfaces):

- **`models`**: domain entities.
- **`dtos`**: input (`*Input`) and query filter (`*Filter`) structs.
- **`repositories`**: database access and queries via `sqlc.Queries` (`pgx/v5`).
- **`services`**: business logic returning `models` entities (they define repository interfaces and never import `presenters`).
- **`presenters`**: HTTP `*Response` structs, `SelectOption`, and `To*Response` converters.
- **`handlers`**: HTTP request handling, input validation, service interface definitions, formatting via `presenters`, and error mapping via `handlererrors/`.
- **`routes`**: route/endpoint registration.

To build new features, the following order should be followed:
model / dtos / presenters -> repository -> service -> handler -> route

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) `>= 1.24.0`
- [PostgreSQL](https://www.postgresql.org/download/) `>= 18`
- [Docker](https://docs.docker.com/get-docker/) or [Podman](https://podman.io/docs/installation)
- [Just](https://just.systems/) (optional, for command runner)

### Steps

```bash
git clone [https://github.com/Nickolaz47/cabgen_backend.git](https://github.com/Nickolaz47/cabgen_backend.git)
cd cabgen_backend
go mod tidy
```

## Configuration

Create a `.env` file in the project root with the following variables:

```env
# Database
DB_HOST=
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_SSLMODE=disable   # PostgreSQL TLS mode (disable | require | verify-full ...)

# JWT
SECRET_ACCESS_KEY=
SECRET_REFRESH_KEY=

# Frontend
FRONTEND_URL=          # e.g., http://localhost:3000

# API
PORT=                  # e.g., 8080
ENVIRONMENT=           # dev | prod
API_HOST=              # e.g., http://localhost:8080
MAX_UPLOAD_SIZE_MB=    # Upload limit in MB (e.g., 10240; default 10240)
APP_ROOT=              # Overrides the project root directory (auto-detected if empty)

# Default administrator
ADMIN_PASSWORD=

# Platform
PLATFORM_STATUS=       # ok | platformInTesting | maintenance | adminOnly | analysisDisabled

# Email configuration
SENDER_EMAIL=
SENDER_LOGIN=          # SMTP authentication user (falls back to SENDER_EMAIL if empty)
SENDER_PASSWORD=
SMTP_HOST=
SMTP_PORT=

# Redis URL
REDIS_URL=

# Logging
LOG_LEVEL=              # debug | info | warn | error (default: info)

# Analysis Worker — Resources and concurrency (required)
ANALYSIS_CONCURRENCY=   # Number of concurrent analyses
ANALYSIS_CPU=           # CPU limit per analysis (e.g., 6.0)
ANALYSIS_RAM=           # RAM limit per analysis (e.g., 24G)

# Analysis Worker — Bioinformatics tool paths
FASTQC_PATH=
UNICYCLER_PATH=
SPADES_PATH=
CHECKM_PATH=
KRAKEN2_PATH=
KRAKEN_DB_PATH=
BAKTA_DB_PATH=
FASTANI_PATH=
ABRICATE_PATH=
MLST_PATH=
RESFINDER_DB_PATH=

# Analysis Worker — Database paths
CHECKM_DATA_PATH=
POLI_DB_PSEUDO=
POLI_DB_KLEB=
POLI_DB_ENTERO=
POLI_DB_ACINETO=
OTHER_DB_PSEUDO=
OTHER_DB_KLEB=
OTHER_DB_ENTERO=
OTHER_DB_ACINETO=
FASTANI_LIST_KLEB=
FASTANI_LIST_ENTERO=
FASTANI_LIST_ACINETO=
```

> **Note:** with `ENVIRONMENT` set to anything other than `dev`, the API fails to boot when `SECRET_ACCESS_KEY`, `SECRET_REFRESH_KEY`, `ADMIN_PASSWORD` or `SENDER_PASSWORD` are empty. In dev, secrets may be left empty.

## Running the API

### Development Environment

The project uses **Air** for hot reloading.

#### Air Installation

```bash
go install [github.com/cosmtrek/air@latest](https://github.com/cosmtrek/air@latest)
```

#### Execution

```bash
air
```

Ensure the build command in `air.toml` is correctly configured:

```toml
[build]
cmd = "go build -o ./tmp/main ./cmd/server/main.go"
```

### Production Environment

#### Manual Execution

1. Compile the binary:

```bash
go build -o cabgen-backend ./cmd/server
```

2. Run the application:

```bash
./cabgen-backend
```

#### Just (Command Runner)

The project includes a `justfile` for common commands (requires [Just](https://just.systems/) installed).

| Command | Description |
| --- | --- |
| `just up` | Start Docker containers with build |
| `just down` | Stop Docker containers |
| `just build` | Rebuild Docker images |
| `just restart` | Restart Docker containers |
| `just status` | Show Docker container status |
| `just logs` | Logs from all Docker containers |
| `just logs-api` | API logs (Docker) |
| `just logs-worker` | Worker logs (Docker) |
| `just backup` | Database backup (Docker) |
| `just restore <file>` | Restore database backup (Docker) |
| `just up-podman` | Start Podman containers (rootless) |
| `just down-podman` | Stop Podman containers |
| `just build-podman` | Rebuild Podman images |
| `just restart-podman` | Restart Podman containers |
| `just status-podman` | Show Podman container status |
| `just logs-podman` | Logs from all Podman containers |
| `just logs-api-podman` | API logs (Podman) |
| `just logs-worker-podman` | Worker logs (Podman) |
| `just backup-podman` | Database backup (Podman) |
| `just restore-podman <file>` | Restore database backup (Podman) |
| `just release <version>` | Create annotated SemVer tag and push (e.g., `just release 2.3.0`) |

The `justfile` automatically loads variables from `.env`.

## Seeding

On startup, the API automatically seeds the following entities from JSON files in `jsons/`:

- `countries.json`
- `microorganisms.json`
- `origins.json`
- `sequencers.json`
- `laboratories.json`
- `sample_sources.json`
- `health_services.json`

Each table is seeded only if it is empty. The JSON files can be kept out of version control via `.gitignore`.

## Internationalization (i18n)

Supported languages:

- pt-BR
- en-US
- es-ES

The language is detected via the `Accept-Language` header. If missing, the default is `en-US`.

### Behavior in Lists and Searches

For resources containing translated data (such as **origins** and **sample sources**), the requested language directly influences **list** and **search** results.

In these cases:

- Only the translation corresponding to the requested language is returned;
- Other translations are excluded from the response;
- Text searches consider only the active language.

## Response Format and HTTP Status Codes

The API uses a standardized response format:

```json
{
  "data": {},
  "message": "",
  "error": ""
}
```

### Response Fields

#### **data**

Used to return API data.
Present in the following cases:

- Read responses (`GET`)
- Resource creation (`POST`)
- Resource updates (`PUT`)

#### **message**

Used for informative success messages.
Present mainly in:

- Resource creation (`POST`)
- Resource deletion (`DELETE`)

#### **error**

Present **exclusively** when an error occurs during request processing.
Contains a descriptive message of the problem.

### Behavior by HTTP Method

| Method | Fields Returned |
| --- | --- |
| GET | `data` |
| POST | `data`, `message` |
| PUT | `data` |
| DELETE | `message` |

### HTTP Status Codes

| Code | Description |
| --- | --- |
| 200 | Request processed successfully |
| 201 | Resource created successfully |
| 400 | Invalid input or route parameter in wrong format (e.g., invalid UUID) |
| 401 | Request missing authentication token |
| 403 | User disabled or access token expired |
| 404 | Resource not found |
| 409 | Attempt to create a duplicate resource |
| 410 | Resource valid but not found (deleted) |
| 500 | Unexpected internal error |

## Endpoints

Endpoints are organized into three access levels:

- **Public**: No authentication required.
- **Common**: Requires authentication.
- **Admin**: Restricted to administrators.

> **Pagination note:** the user (`GET /api/admin/users`), sample (`GET /api/samples`, `GET /api/admin/samples`) and analysis (`GET /api/analyses`, `GET /api/admin/analyses`) listings support the `?page=N` query param (1-based page, default `1`, 100 items per page) and return `total_pages` in the response body. Analyses and samples are sorted newest first (`created_at DESC`); users are sorted alphabetically by username. An invalid page (non-numeric, less than `1`, or above `1.000.000`) returns `400`.

### Public

#### Health Check

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/health` | Checks the API status |

#### Authentication

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/auth/register` | User registration (requires activation) |
| POST | `/api/auth/login` | Login and returns JWT tokens via cookies |
| POST | `/api/auth/refresh` | Access token renewal |
| POST | `/api/auth/forgot-password` | Password reset request |
| POST | `/api/auth/reset-password` | Password reset |
| POST | `/api/auth/logout` | User logout (works with or without an active session) |

> **Note:** the registration body includes `is_part_of_network` (required boolean), self-declared at signup. Only administrators can change it later; the user sees it in `/api/users/me`.

#### Countries

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/countries` | Lists all countries |

#### Contact

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/contact` | Creates a contact ticket |
| GET | `/api/contact/tickets/:token` | Returns a public ticket and its messages via token |
| POST | `/api/contact/tickets/:token/messages` | Sends a public reply to a ticket via token |

#### Metrics

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/metrics` | Returns general platform metrics (total samples, countries, species, and resistance genes) |

### Common

#### Authentication

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/auth/me` | Returns authenticated user data |

#### User

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/users/me` | Authenticated user data |
| GET | `/api/users/me/metrics` | Metrics for the authenticated user's analyses (by status, by type with average/p95 duration, top species, all resistance genes sorted by frequency, and samples per month over the last 12 months) |
| PUT | `/api/users/me` | Updates authenticated user data |
| POST | `/api/users/me/update-password` | Updates the authenticated user's password |
| POST | `/api/users/me/request-email-update` | Requests an email update and sends a confirmation link |
| POST | `/api/users/me/confirm-email-update` | Confirms the email update using the token from the link |
| DELETE | `/api/users/me` | Deletes the authenticated user's account |

#### Sample

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/samples` | Lists all user samples (input: origin code, partial search) |
| GET | `/api/samples/:sampleId` | Returns a specific sample |
| POST | `/api/samples` | Creates a new sample |
| GET | `/api/samples/download/template` | Downloads the .xlsx sample template |
| POST | `/api/samples/table` | Creates samples in bulk from an .xlsx spreadsheet |
| PUT | `/api/samples/:sampleId/upload` | Uploads files (FASTQ/FASTA) |
| PUT | `/api/samples/:sampleId` | Updates sample data |
| DELETE | `/api/samples/:sampleId` | Deletes a sample |

#### Analysis

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/analyses` | Lists all user analyses (filters: originCode — origin code, partial; type — exact: GENOME, FASTQC, COMPLETE) |
| GET | `/api/analyses/:analysisId` | Returns a specific analysis |
| GET | `/api/analyses/:analysisId/download/zip` | Downloads the analysis ZIP file |
| POST | `/api/analyses` | Creates and starts a new analysis |
| POST | `/api/analyses/batch` | Creates and starts analyses in batch for the authenticated user's samples (max. 100 IDs per request) |
| POST | `/api/analyses/download/tsv` | Downloads batch TSV |
| DELETE | `/api/analyses/:analysisId` | Deletes an analysis |

#### Select Options

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/select-options/enum` | Returns enum data for frontend selects (roles, taxons, genders, health service types, and analysis types) |
| GET | `/api/select-options/form` | Returns active entities for frontend selects (laboratories, sequencers, health services, origins, microorganisms, and sample sources) |

#### Cities

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/cities` | Returns Brazilian cities for the frontend select |

### Admin

Administrative endpoints follow the full CRUD pattern for **Users**, **Origins**, **Sequencers**, **Sample Sources**, **Laboratories**, **Microorganisms**, **Health Services**, **Samples**, **Analyses**, and **Tickets**:

#### User

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/users` | Lists all users (filters: input — name, username or email, partial; userRole — exact: Admin, Collaborator; active — exact: true/false) |
| GET | `/api/admin/users/usernames` | Lists all usernames (alphabetical order) for filter selects |
| GET | `/api/admin/users/:id` | Returns a specific user |
| POST | `/api/admin/users` | Creates a pre-activated user |
| PUT | `/api/admin/users/:id` | Updates a user |
| PATCH | `/api/admin/users/:id/activate` | Activates a user |
| PATCH | `/api/admin/users/:id/deactivate` | Deactivates a user |
| DELETE | `/api/admin/users/:id` | Deletes a user |

#### Country

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/countries` | Lists all countries |
| GET | `/api/admin/countries/:code` | Returns a specific country |
| GET | `/api/admin/countries/search` | Searches countries by name (name: name in the request language, partial) |
| POST | `/api/admin/countries` | Creates a new country |
| PUT | `/api/admin/countries/:code` | Updates a country |
| DELETE | `/api/admin/countries/:code` | Deletes a country |

#### Origin

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/origins` | Lists all origins |
| GET | `/api/admin/origins/:id` | Returns a specific origin |
| GET | `/api/admin/origins/search` | Searches origins by name (name: name in the request language, partial) |
| POST | `/api/admin/origins` | Creates a new origin |
| PUT | `/api/admin/origins/:id` | Updates an origin |
| DELETE | `/api/admin/origins/:id` | Deletes an origin |

#### Sequencer

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/sequencers` | Lists all sequencers |
| GET | `/api/admin/sequencers/:id` | Returns a specific sequencer |
| GET | `/api/admin/sequencers/search` | Searches sequencers (brandOrModel: brand or model, partial) |
| POST | `/api/admin/sequencers` | Creates a new sequencer |
| PUT | `/api/admin/sequencers/:id` | Updates a sequencer |
| DELETE | `/api/admin/sequencers/:id` | Deletes a sequencer |

#### Sample Source

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/sample-sources` | Lists all sample sources |
| GET | `/api/admin/sample-sources/:id` | Returns a specific sample source |
| GET | `/api/admin/sample-sources/search` | Searches sample sources (nameOrGroup: name or group in the request language, partial) |
| POST | `/api/admin/sample-sources` | Creates a new sample source |
| PUT | `/api/admin/sample-sources/:id` | Updates a sample source |
| DELETE | `/api/admin/sample-sources/:id` | Deletes a sample source |

#### Laboratory

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/laboratories` | Lists all laboratories |
| GET | `/api/admin/laboratories/:id` | Returns a specific laboratory |
| GET | `/api/admin/laboratories/search` | Searches laboratories (nameOrAbbreviation: name or abbreviation, partial) |
| POST | `/api/admin/laboratories` | Creates a new laboratory |
| PUT | `/api/admin/laboratories/:id` | Updates a laboratory |
| DELETE | `/api/admin/laboratories/:id` | Deletes a laboratory |

#### Microorganism

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/microorganisms` | Lists all microorganisms |
| GET | `/api/admin/microorganisms/:id` | Returns a specific microorganism |
| GET | `/api/admin/microorganisms/search` | Searches microorganisms (species: species or variety in the request language, partial) |
| POST | `/api/admin/microorganisms` | Creates a new microorganism |
| PUT | `/api/admin/microorganisms/:id` | Updates a microorganism |
| DELETE | `/api/admin/microorganisms/:id` | Deletes a microorganism |

#### Health Service

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/health-services` | Lists all health services |
| GET | `/api/admin/health-services/:id` | Returns a specific health service |
| GET | `/api/admin/health-services/search` | Searches health services by name (name, partial) |
| POST | `/api/admin/health-services` | Creates a new health service |
| PUT | `/api/admin/health-services/:id` | Updates a health service |
| DELETE | `/api/admin/health-services/:id` | Deletes a health service |

#### Sample

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/samples` | Lists all samples (input: origin code, partial search) |
| GET | `/api/admin/samples/:sampleId` | Returns a specific sample |
| POST | `/api/admin/samples` | Creates a new sample |
| GET | `/api/admin/samples/download/template` | Downloads the .xlsx sample template |
| POST | `/api/admin/samples/table` | Creates samples in bulk from an .xlsx spreadsheet |
| PUT | `/api/admin/samples/:sampleId/upload` | Uploads files (FASTQ/FASTA) |
| PUT | `/api/admin/samples/:sampleId` | Updates sample data |
| DELETE | `/api/admin/samples/:sampleId` | Deletes a sample |

#### Analysis

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/analyses` | Lists all analyses (filters: originCode — origin code, partial; type — exact: GENOME, FASTQC, COMPLETE; username — owner's username, exact) |
| GET | `/api/admin/analyses/:analysisId` | Returns a specific analysis |
| GET | `/api/admin/analyses/:analysisId/download/zip` | Downloads the analysis ZIP file |
| GET | `/api/admin/analyses/:analysisId/:fastqcReport` | Renders the analysis FastQC (HTML) report |
| POST | `/api/admin/analyses` | Creates and starts a new analysis |
| POST | `/api/admin/analyses/batch` | Creates and starts analyses in batch for a user's samples (max. 100 IDs per request) |
| POST | `/api/admin/analyses/download/tsv` | Downloads batch TSV |
| POST | `/api/admin/analyses/download/dashboard` | Downloads the dashboard TSV for in-network samples; 404 when there are no analyses |
| PUT | `/api/admin/analyses/:analysisId` | Updates analysis status/results |
| DELETE | `/api/admin/analyses/:analysisId` | Deletes an analysis |

#### Ticket

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/tickets` | Lists all tickets (filters: status — exact: OPEN, IN_PROGRESS, RESOLVED; admin — administrator ID, exact) |
| GET | `/api/admin/tickets/:ticketId` | Returns a specific ticket |
| GET | `/api/admin/tickets/:ticketId/messages` | Lists messages of a ticket |
| POST | `/api/admin/tickets/:ticketId/messages` | Replies to a ticket as an administrator |
| PUT | `/api/admin/tickets/:ticketId/assign` | Assigns a ticket to an administrator |
| PUT | `/api/admin/tickets/:ticketId/resolve` | Resolves a ticket |
| DELETE | `/api/admin/tickets/:ticketId` | Deletes a ticket |

#### Emails

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/admin/emails` | Sends an email to an arbitrary address (payload: `email`, `subject`, `body`) |
| POST | `/api/admin/emails/users/:userId` | Queues a custom email for a user (payload: `subject`, `body`) |
| POST | `/api/admin/emails/broadcast` | Queues a custom email for all active users (payload: `subject`, `body`) |

> Emails are sent asynchronously by the email worker. Subject and body are treated as plain text and rendered in the site's standard template, in the recipient user's language (for arbitrary addresses, the request language).

#### Metrics

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/metrics` | Returns general platform metrics (samples, countries, species, resistance genes, users and samples inside/outside the network, analyses by status, analyses by type with average/p95 duration, top resistance genes, samples per month (12-month sliding window), and queue wait average/p95, top countries, and species breakdown) |

#### Elapsed Times

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/elapsed-times` | Lists elapsed time records for pipeline steps (optional `?step=FastQC\|Unicycler\|Bakta\|CheckM2\|Kraken2\|Species\|Abricate\|Coverage` filter) |
| GET | `/api/admin/elapsed-times/stats` | Returns aggregated step statistics (`total_runs`, `average_duration`, `min_duration`, `max_duration`, `p50_duration`, `p95_duration`, `p99_duration`; optional `?step=` filter) |
| GET | `/api/admin/elapsed-times/analyses/:analysisId` | Lists elapsed times for a specific analysis |
| GET | `/api/admin/elapsed-times/analyses/:analysisId/total` | Returns the accumulated total duration for an analysis (`analysis_id`, `total_duration`) |
| GET | `/api/admin/elapsed-times/:elapsedTimeId` | Returns an elapsed time record by ID |
| DELETE | `/api/admin/elapsed-times/:elapsedTimeId` | Deletes an elapsed time record by ID |

> Execution durations (in milliseconds) are recorded automatically by `worker-analysis` whenever each pipeline step (`FastQC`, `Unicycler`, `Bakta`, `CheckM2`, `Kraken2`, `Species`, `Abricate`, and `Coverage`) completes successfully.

#### Audit

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/admin/audit` | Lists audit logs (filters: event — exact; source — IP, partial; status — exact; date — day in UTC; user — user ID, exact) |
| GET | `/api/admin/audit/select-options` | Audit events and users for the page filters |

How it works: the handler marks the audit event (`SetAuditEvent`), the `AuditMiddleware` completes the record with the **real HTTP status** and the authenticated user, and the `AuditService` persists it asynchronously (`source` = client IP). Endpoints that are not marked do not generate audit records.

- **Audited**: full authentication (`register`, `login`, `refresh`, `forgot-password`, `reset-password`, `logout`, `me`), account operations (`/api/users/me/*`), contact, and all admin endpoints (except `GET /api/admin/audit` itself)
- **Not audited (by design)**: select-options, cities, and public read endpoints (countries, health, metrics)
- **Metadata** (`Audit.Metadata`, JSON): `auth_identity` — identifier attempted in anonymous flows (login, register, password reset, contact); `analysis_id`, `sample_id` and `analysis_type` — the analysis operation trio; `user_id`, `ticket_id`, `country_code`, etc. — target of mutations (created ID on successes, target on failures)

## Uploads Directory Organization

The uploads directory is organized as follows:

```bash
uploads/
└── users/
    └── {user_id}/
        └── samples/
            └── {sample_id}/
                ├── reads_R1.fastq
                ├── reads_R2.fastq
                ├── genome.fasta
                └── analyses/
                    └── {analysis_id}/
                        ├── qc/
                        ├── assembly/
                        ├── amr/
                        └── report/
```

> **Note:** For `FASTQC` analyses, only FastQ files are required. For `GENOME` analyses, both FastQ and FASTA are accepted. For `COMPLETE` analyses, FastQ is required.

- **`qc/`**: quality control of the raw reads (FastQC).
- **`assembly/`**: everything derived from the assembly — contigs (Unicycler), coverage, assembly quality (CheckM2), species identification (Kraken2/FastANI), and annotation (Bakta).
- **`amr/`**: resistance, virulence, plasmid, MLST, and point mutation results (ABRicate + ResFinder/VFDB/PlasmidFinder, `mlst`, BLASTx).
- **`report/`**: consolidated final report with the clinically relevant results.

## Tests

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run a specific package
go test ./internal/services/...
```

### Testing Patterns

- **Table-driven tests**: data-driven test cases using test tables
- **Mocks**: mock implementations in `internal/testutils/mocks/`
- **Test data factories**: factory functions in `internal/testutils/models/`
- **Context helpers**: test utilities in `internal/testutils/`
- **Database tests**: real PostgreSQL via [Testcontainers](https://golang.testcontainers.org/) (`postgres:18-alpine`), requiring Docker. A single container is started per test package, migrations run once on a *template* database, and each test gets a clean, isolated copy of it

## Code Standards

### Architecture

The project follows a layered architecture:

```
model -> repository -> service -> handler -> route
```

Each layer has a single responsibility and depends only on the layer below it (with consumer-defined interfaces: repository interfaces live in `services/` and service interfaces live in each `handlers/` package).

### Error Handling

- Services return **sentinel errors** (e.g., `apperrors.ErrNotFound`, `apperrors.ErrConflict`) defined in `internal/apperrors/`
- Pipeline errors live in `internal/pipeline/errors.go` (e.g., `ErrFastQC`, `ErrCorruptedInput`)
- Handlers map sentinel errors to appropriate HTTP status codes via `internal/handlers/handlererrors/` using `errors.Is()`
- Analysis errors are translated by language via `errorMessageTranslations` in `internal/presenters/analysis.go`

### Validation

- **Input validation**: [go-playground/validator](https://github.com/go-playground/validator) via struct tags
- **Sanitization**: [go-sanitize](https://github.com/mrz1836/go-sanitize) for cleaning user input

### Response Format

All API responses follow the `APIResponse` struct:

```go
type APIResponse struct {
    Error   string `json:"error,omitempty"`
    Message string `json:"message,omitempty"`
    Data    any    `json:"data,omitempty"`
}
```

Messages use i18n message IDs for translation.

### Internationalization (i18n)

- Library: [go-i18n](https://github.com/nicksnyder/go-i18n)
- Supported languages: `pt-BR`, `en-US`, `es-ES`
- Detection: `Accept-Language` header
- Default language: `en-US`

## Middlewares

| Middleware | Description |
| --- | --- |
| `RequestIDMiddleware` | Generates a correlation ID (UUID) per request, returns it in the `X-Request-ID` header and injects it into the context |
| `AuthMiddleware` | Validates JWT from cookies and injects the user and `user_id` into the context (for log correlation) |
| `AdminMiddleware` | Checks if the authenticated user has admin role |
| `LoggerMiddleware` | Logs request details (including `request_id`) to console and file |
| `I18nMiddleware` | Detects language from `Accept-Language` header and injects localizer into context |
| `OriginCheckMiddleware` | Blocks mutating methods whose `Origin` differs from the allowed frontend (403) |
| `RateLimitPerMinute` | Per-route, per-IP rate limit (429): `register` 3/min, `login` 5/min, `forgot-password`/`reset-password` 3/min, `contact` 5/min |
| `AuditMiddleware` | Builds the audit input, captures the real HTTP status and user after the handler, and asynchronously persists marked events |

## Logs

- **Destination**: JSON files in `./logs/` (`api.log`, `worker-email.log`, `worker-analysis.log`), with automatic rotation (50 MB, 30 compressed backups)
- **Level**: controlled by `LOG_LEVEL` (`debug | info | warn | error`, default `info`)
- **Console**: in dev environment, requests are also logged to stdout

### Transaction correlation

Every request receives a `request_id` (UUID), returned in the `X-Request-ID` response header and included in **all** log lines of that transaction — in the API and in the services it calls. Async tasks use the asynq task ID in the same field.

| Field | Description |
| --- | --- |
| `request_id` | Correlation: present in all lines of the same request/task |
| `user_id` | Authenticated user — present on the request line and in all service lines of the transaction |
| `user_id` | Authenticated user — present on the request line and all service lines of the transaction |
| `sample_id`, `analysis_id`, `ticket_id` | Target entity of the operation |
| `service`, `func`, `error_type` | Where and what failed |

### Log levels

- `ERROR`: unexpected system failure (database unavailable, pipeline error, etc.)
- `WARN`: expected business outcome (wrong password, record not found, unauthorized access)

### Debugging in practice

To investigate an error reported by a user, filter by their lines and group by transaction:

```bash
# All transactions from a user
grep '"user_id":"<id>"' logs/api.log | jq -r '.request_id' | sort -u

# All lines from a specific transaction
grep '<request_id>' logs/api.log

# Full history of a sample
grep '"sample_id":"<id>"' logs/api.log
```

The `X-Request-ID` header is present in every response — the frontend can display it alongside errors so support can locate the exact transaction in the logs.

## Database

- **Production**: PostgreSQL `>= 18`
- **Tests**: PostgreSQL in a container ([Testcontainers](https://golang.testcontainers.org/); requires Docker)
- **Data access**: [sqlc](https://sqlc.dev/) + [pgx/v5](https://github.com/jackc/pgx). Queries live in `internal/queries/*.sql` and the Go code is generated into `internal/sqlc` (`sqlc generate`)
- **Migrations**: [Goose](https://github.com/pressly/goose), in `internal/migrations/*.sql` (embedded in the binary and applied automatically when the API starts). Every schema change requires a new migration and, if queries or columns change, regenerating sqlc
- **Seed data**: loaded from JSON files in `jsons/` on startup (only if table is empty)

### Models

User, Country, Origin, Sequencer, SampleSource, Laboratory, Microorganism, HealthService, Sample, Analysis, Ticket, PasswordReset, EmailUpdateRequest, Audit

## Async Workers

- **Task queue**: [Redis](https://redis.io/) with [Asynq](https://github.com/hibiken/asynq)
- **Containers**: workers run in separate containers via Docker Compose

### Workers

| Worker | Description |
| --- | --- |
| `worker-email` | Sends emails asynchronously (account activation, password reset, email update) |
| `worker-analysis` | Runs bioinformatics pipeline on samples |

### Bioinformatics Tools

FastQC, Unicycler, SPAdes, Bakta, CheckM2, Kraken2, FastANI, ABRicate, MLST, BLAST

### ABRicate result filters

ABRICate (v1.4.0) runs with its own defaults (identity ≥ 80%, coverage ≥ 80%). The pipeline then applies the table's limits in Go.

| Database | Coverage | Identity | Basis |
| --- | --- | --- | --- |
| ResFinder | ≥ 90% | ≥ 90% | CABGen criterion, more restrictive than the ResFinder CLI defaults (coverage 60%, identity 80%), to reduce gene fragments and false positives |
| VFDB | ≥ 80% | ≥ 80% | ABRicate standards (`--mincov 80 --minid 80`), only re-confirmed in Go |
| PlasmidFinder | ≥ 80% | ≥ 90% | Identity 90% is the `plasmidfinder.py` script default (confirmed in its `add_argument`); coverage follows the ABRICate floor (80/80) — the script would allow 60% |

**Note**: `Van*` genes are kept regardless of the table's limits, provided they pass the ABRICate 80/80 floor.

**References:**

- [Seemann T. Abricate: mass screening of contigs for antimicrobial and virulence genes](https://github.com/tseemann/abricate) — 80/80 thresholds (`abricate --help`, v1.4.0)
- Bortolaia V, et al. ResFinder 4.0 for predictions of phenotypes from genotypes. J Antimicrob Chemother. 2020;75(12):3491-3500. [doi:10.1093/jac/dkaa345](https://doi.org/10.1093/jac/dkaa345) — ResFinder tool/database
- Zankari E, et al. Identification of acquired antimicrobial resistance genes. J Antimicrob Chemother. 2012;67(11):2640-4. [doi:10.1093/jac/dks261](https://doi.org/10.1093/jac/dks261) — historical reference
- Liu B, et al. VFDB 2022: a general classification scheme for bacterial virulence factors. Nucleic Acids Res. 2022;50(D1):D912-D917. ([PMC8728188](https://pmc.ncbi.nlm.nih.gov/articles/PMC8728188/); [VFDB](http://www.mgc.ac.cn/VFs/)) — database
- Carattoli A, et al. In Silico Detection and Typing of Plasmids using PlasmidFinder and Plasmid Multilocus Sequence Typing. Antimicrob Agents Chemother. 2014;58(7):3895-903. [doi:10.1128/AAC.02412-14](https://doi.org/10.1128/AAC.02412-14) — PlasmidFinder method/database
- [CGE ResFinder (CLI)](https://github.com/genomicepidemiology/resfinder) — 80/60 standards
- [CGE PlasmidFinder](https://github.com/genomicepidemiology/plasmidfinder) — -l/-t parameters (`plasmidfinder.py` script defaults: coverage 60%, identity 90%)

### Analysis Types

The platform supports three analysis types, each with different input requirements:

| Type | Description | Input Files |
| --- | --- | --- |
| `FASTQC` | Raw reads quality control | FastQ (R1 + R2) |
| `GENOME` | Full genomics pipeline | FastQ (R1 + R2) **or** FASTA |
| `COMPLETE` | FastQC + Full genomics | FastQ (R1 + R2) |

**FASTA-only support:** The `GENOME` type accepts both FastQ read pairs and pre-assembled FASTA files. When only FASTA is provided, Unicycler is skipped and the file is used directly for subsequent steps (Bakta, CheckM2, Kraken2, ABRicate, etc.).

### Docker Compose

Workers run in separate containers alongside the API. See `docker-compose.yaml` for the full setup.
