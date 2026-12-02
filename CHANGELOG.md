# Changelog

All notable changes are listed here. Versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- Project skeleton: Gin router, config from environment, JSON error format, request ID and logging middleware.
- `POST /api/v1/tickets` and `GET /api/v1/tickets/{id}`.
- `GET /healthz`.
- Unit tests for ticket creation and ID validation.
- Docker, docker-compose and CI (gofmt, vet, test, image build).
- MIT license.
