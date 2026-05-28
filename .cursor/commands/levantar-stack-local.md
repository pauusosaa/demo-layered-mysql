---
description: Levantar MySQL (Docker) y la API Go para desarrollo local
---

En el directorio del proyecto `demo-layered-mysql`:

1. Arrancar MySQL: `docker compose up -d`
2. Esperar a que el healthcheck de MySQL esté OK (unos segundos la primera vez).
3. Exportar DSN si hace falta: `export DATABASE_DSN='demo:demo@tcp(127.0.0.1:3306)/demo?parseTime=true'`
4. Ejecutar la API: `go run ./cmd/api`

Comprobar: `curl -s http://localhost:8080/health`
