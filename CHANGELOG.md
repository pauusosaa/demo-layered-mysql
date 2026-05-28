# Changelog

Registro de cambios relevantes del proyecto **demo-layered-mysql**.

El formato se inspira en [Keep a Changelog](https://keepachangelog.com/es-ES/1.0.0/) y las versiones siguen [Semantic Versioning](https://semver.org/lang/es/).

## [Unreleased]

## [0.1.0] — 2026-05-11

Primera versión publicada del demo (commit inicial en Git: *Initial demo: layered MySQL articles CRUD*).

### Added
- Esquema `articles` en `deploy/mysql/init.sql`: `id`, `name`, `description`, `price`, `stock`, `created_at`.
- Endpoints de artículos:
  - `GET /health` — comprobación simple
  - `GET /articles` — listado ordenado por `id` descendente
  - `POST /articles` — alta (cuerpo JSON: `name`, `description`, `price`, `stock`)
  - `PUT /articles/{id}` — actualización completa del recurso
  - `DELETE /articles/{id}` — borrado (respuesta `204 No Content` si ok)
- Validaciones en service: nombre no vacío (tras `TrimSpace`), precio estrictamente mayor que cero, stock mayor o igual que cero.
