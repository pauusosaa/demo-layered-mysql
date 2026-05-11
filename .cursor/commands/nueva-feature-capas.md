---
description: Añadir una nueva capacidad siguiendo handler → service → repository
---

Al implementar una feature nueva en este repo:

1. **Dominio**: definir o extender tipos en `internal/domain/`.
2. **Repository**: ampliar la interfaz en `internal/repository/` y la implementación MySQL; si hace falta, migración SQL en `deploy/mysql/` (y documentar cómo aplicarla en entornos ya creados).
3. **Service**: reglas de negocio, validaciones y orquestación en `internal/service/` (sin imports de `net/http`).
4. **Handler**: JSON, status HTTP y extracción de path/query en `internal/handler/`; delegar todo lo demás al service.
5. **Wire**: registrar rutas en `cmd/api/main.go` con `http.ServeMux` y métodos HTTP explícitos.

Mantener `context.Context` en repository y service.
