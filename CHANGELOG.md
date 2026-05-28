# Changelog

Registro de cambios relevantes del proyecto **demo-layered-mysql**.

El formato se inspira en [Keep a Changelog](https://keepachangelog.com/es-ES/1.0.0/) y las versiones siguen [Semantic Versioning](https://semver.org/lang/es/).

## [Unreleased]

## [0.2.0] — 2026-05-28

### Added

- Validación de descripción obligatoria en `Create` y `Update` (tras `TrimSpace`, no puede quedar vacía).
- Tests unitarios de `Create` en `internal/service` (patrón Arrange / Act / Assert) y mock `ArticleRepositoryMock`.
- Commands de Cursor: `describir-pr`, `actualizar-changelog`, `generar-tests`, `levantar-stack-local`, `nueva-feature-capas`.

### Removed

- Campo `stock` del artículo en dominio, API, repository y columna en `deploy/mysql/init.sql` (se reintroducirá en una demo posterior).

### Changed

- Cuerpo JSON de alta y actualización: `name`, `description`, `price` (sin `stock`).

## [0.1.0] — 2026-05-11

Primera versión publicada del demo (commit inicial: *Initial demo: layered MySQL articles CRUD*).

### Added

- API HTTP en Go (`cmd/api`) con arquitectura por capas: domain, repository, service, handler.
- Esquema `articles` en `deploy/mysql/init.sql`: `id`, `name`, `description`, `price`, `created_at`.
- `docker-compose.yml` con MySQL 8.4.
- Endpoints:
  - `GET /health`
  - `GET /articles` — listado
  - `POST /articles` — alta (`name`, `description`, `price`)
  - `PUT /articles/{id}` — actualización
  - `DELETE /articles/{id}` — borrado (`204` si ok)
- Validaciones en service: nombre no vacío, precio mayor que cero.

### Notas

- La primera creación del volumen de Docker ejecuta `init.sql`; en bases ya existentes hay que aplicar el DDL manualmente si hace falta.
