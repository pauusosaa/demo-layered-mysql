# Changelog

Registro de cambios relevantes del proyecto **demo-layered-mysql**.

El formato se inspira en [Keep a Changelog](https://keepachangelog.com/es-ES/1.0.0/) y las versiones siguen [Semantic Versioning](https://semver.org/lang/es/).


## [0.2.0] — 2026-05-28

Stock al crear un artículo (HU-ART-001).

### Added

- Campo `stock` en `domain.Article` y columna `stock INT NOT NULL DEFAULT 0` en `deploy/mysql/init.sql`.
- Validación en service: `stock` no puede ser negativo; respuesta HTTP **400** con `stock cannot be negative`.
- Tests unitarios de `ArticleService.Create` con stock (caso feliz, stock cero y stock inválido).
- Historia de usuario en `docs/historia-usuario-stock-articles.md`.

### Changed

- `POST /articles` — el cuerpo y la respuesta **201** incluyen `stock` además de `name`, `description` y `price`.

### Notas

- `PUT`, `GET /articles` y `DELETE` no exponen ni modifican `stock` en esta versión.
- En bases MySQL ya existentes (volumen Docker previo) hay que aplicar el DDL de `stock` manualmente; ver nota en [0.1.0].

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
