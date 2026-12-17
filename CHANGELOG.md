# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.3.0] - 2026-12-16

### Added

- Pipeline step elapsed time tracking (`elapsed_times` table with `ON DELETE SET NULL`, `sqlc` queries, models, presenters, repository, service, admin handler, audit events, i18n messages, and `/api/admin/elapsed-times` endpoints including per-step aggregated stats: `total_runs`, average, min, max, p50, p95, p99).
- Automatic best-effort duration recording (in milliseconds) in `AnalysisRunnerService` upon successful completion of each pipeline step (`FastQC`, `Unicycler`, `Bakta`, `CheckM2`, `Kraken2`, `Species`, `Abricate`, `Coverage`).
- Route registration test suites for `public`, `common`, and `admin` route packages (`internal/routes/...`) with shared `testutils.AssertRoutes` helper.

### Changed

- Updated batch analysis TSV export (`GenerateMetricsTSV`) to include all 13 fixed VFDB category columns plus `vfdb_other`.
- Improved error handling for empty or invalid FASTA inputs in the Bakta pipeline step with user-facing messages (`en`, `pt`, `es`).
- Removed unused `json` struct tags from domain models (`Laboratory`, `Origin`), standardized test naming across repositories/presenters/handlers, and documented `/api/admin/elapsed-times` in `README.md` and `README.en.md`.

## [2.2.1] - 2026-12-15

### Added

- Added `just release <version>` recipe to `justfile` (validating SemVer, `main` branch, clean tree, and `CHANGELOG.md` entry before tagging and pushing).

### Changed

- Refactored batch analysis TSV export (`GenerateMetricsTSV`) into a matrix layout matching the frontend grouping: fixed antibiotic class columns (`amr_*`) with allele confidence percentages, dynamic virulence category columns (`vfdb_*`), and plasmids formatted with identity/coverage percentages.
- Added comparison table against the legacy Node.js/EJS and Python pipeline versions in `README.md` and `README.en.md`.
- Removed the completed `TODO` checklist from `README.md`.

## [2.2.0] - 2026-12-14

### Added

- Ticket conversation threads (`ticket_messages` table and `tickets.access_token`) with public (`GET /api/contact/tickets/:token`, `POST /api/contact/tickets/:token/messages`) and admin (`GET /api/admin/tickets/:ticketId/messages`, `POST /api/admin/tickets/:ticketId/messages`) endpoints, auto-assignment on open ticket reply, and blocking replies on resolved tickets.
- Ticket confirmation and admin reply emails including the direct conversation link (`<FrontendURL>/tickets/<token>`), plus a centralized automated no-reply footer across all email templates (`en`, `pt`, `es`).

### Changed

- Replaced global environment variables with explicit configuration structs injected into auth, middlewares, analysis, and email services.
- Refactored architecture to clean layered dependencies: consumer-defined interfaces moved into `services` and `handlers`, and separation of `internal/apperrors`, `internal/dtos`, and `internal/presenters`.
- Improved bioinformatics pipeline error messages to identify the failing step and provide actionable guidance to users.
- Added involved IDs to `downloadZip` and `downloadBatchTSV` audit events.

### Fixed

- Fixed `UploadFiles` to write to temporary files before replacing existing ones, avoiding file corruption/loss on re-uploads.
- Fixed audit event overwrite in `GET /api/admin/tickets/:ticketId`.

## [2.1.1] - 2026-12-09

### Added

- Mapped bioinformatics tool user errors and timeouts with i18n translations (`en`, `pt`, `es`).

### Fixed

- Prevented duplicate FASTQ file uploads and preserved reused files on re-upload.

## [2.1.0] - 2026-12-09

### Changed

- Migrated all repositories from GORM to `pgx/v5`, type-safe `sqlc` queries, and versioned `Goose` migrations, and removed GORM.
- Updated repository integration tests to run against real PostgreSQL 18 containers via Testcontainers.
- Updated project directory organization and CI workflow (`ci.yaml`).

### Fixed

- Added migrations for missing timestamps, GORM timestamp defaults, and `ON DELETE` foreign key constraints.

## [2.0.0] - 2026-11-23

### Added

- Complete rewrite of the CABGen backend in Go + Gin + PostgreSQL, replacing the legacy Node.js/EJS + MongoDB monolith (`aureus_backend`) and standalone Python polling pipeline (`cabgen_pipeline`).
- Dedicated asynchronous workers (`worker-analysis`, `worker-email`) backed by Asynq + Redis with graceful shutdown and request timeouts.
- Batch analysis creation, FASTA-only (`GENOME`) analysis support, assembly reuse/cleanup, tool version tracking, and batch TSV/dashboard downloads.
- Cookie-based JWT authentication with refresh tokens, `Origin` checks, per-route rate limiting, asynchronous audit logging, structured JSON logs (`zap`), and i18n (`pt-BR`, `en-US`, `es-ES`).
- Admin direct, user-targeted, and broadcast email endpoints, platform status/metrics endpoints, and GPL v3 license.

[Unreleased]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.3.0...HEAD
[2.3.0]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.2.1...v2.3.0
[2.2.1]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.2.0...v2.2.1
[2.2.0]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.1.1...v2.2.0
[2.1.1]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/Nickolaz47/cabgen_backend/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/Nickolaz47/cabgen_backend/releases/tag/v2.0.0
