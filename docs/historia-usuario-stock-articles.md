# Historia de usuario: stock al crear un artículo

| Campo | Valor |
|-------|--------|
| **ID** | HU-ART-001 |
| **Título** | Registrar stock al dar de alta un artículo |
| **Prioridad** | Media |
| **Estado** | Pendiente |
| **Épica** | Catálogo de artículos (demo layered + MySQL) |

---

## Narrativa

**Como** administrador de la tienda,  
**quiero** indicar el **stock** (cantidad disponible) al dar de alta un artículo en el catálogo,  
**para** registrar cuántas unidades hay disponibles desde el momento en que el producto se publica.

---

## Alcance

### Endpoint en alcance

| Método | Ruta | Rol en esta HU |
|--------|------|----------------|
| `POST` | `/articles` | Recibir `stock` en el cuerpo, validarlo, persistirlo y devolverlo en la respuesta |

### Fuera de alcance (otras historias)

| Método | Ruta | Nota |
|--------|------|------|
| `PUT` | `/articles/{id}` | Actualizar stock u otros campos (HU-ART-002) |
| `GET` | `/articles` | Listado con `stock` (HU-ART-003) |
| `GET` | `/articles/{id}` | Detalle por id (HU-ART-004) |
| `DELETE` | `/articles/{id}` | Sin cambios |

### Incluye

- Campo `stock` en `domain.Article` y en el JSON de **respuesta** de `POST /articles`.
- Columna `stock` en tabla `articles` en `deploy/mysql/init.sql`.
- Cuerpo JSON de alta con `name`, `description`, `price` y `stock`.
- Validación en **service**: `stock` no puede ser negativo al crear.
- Tests unitarios de `Create` con stock (caso feliz y stock inválido).
- Entrada en `CHANGELOG.md`.

### No incluye

- Modificar stock en **actualización** (`PUT`).
- Exponer `stock` en consultas (`GET`).
- Reservar o descontar stock al vender.
- Stock mínimo, alertas o integraciones externas.

---

## Criterios de aceptación

### CA-1 — Esquema de base de datos

- **Dado** un entorno MySQL nuevo con el script de inicialización,  
  **cuando** se ejecuta `init.sql`,  
  **entonces** la tabla `articles` define `stock INT NOT NULL` (por ejemplo con default `0`).

### CA-2 — Crear artículo con stock

- **Dado** la API en ejecución,  
  **cuando** envío `POST /articles` con `name`, `description`, `price` y `stock` válidos,  
  **entonces** recibo **201** y el JSON del artículo creado incluye el `stock` persistido.

**Ejemplo de cuerpo:**

```json
{
  "name": "Mesa de comedor Helga",
  "description": "Tablero rectangular de roble envejecido, patas de metal negro mate.",
  "price": 429.99,
  "stock": 12
}
```

### CA-3 — Stock negativo rechazado en el alta

- **Dado** un `POST /articles` con `stock` menor que cero,  
  **cuando** la petición es procesada por el service,  
  **entonces** la API responde **400** (por ejemplo `stock cannot be negative`) y **no** se crea el artículo.

### CA-4 — Arquitectura por capas

- **Dado** el patrón del proyecto,  
  **cuando** se implementa el alta con stock,  
  **entonces** validan en **service**, JSON en **handler**, y `INSERT` en **repository** (`Create`).

---

## Tareas técnicas sugeridas (checklist)

- [ ] **Domain:** `Stock int` con `json:"stock"` en `internal/domain/article.go`.
- [ ] **SQL:** columna `stock` en `deploy/mysql/init.sql`.
- [ ] **Repository:** `stock` en `INSERT` de `Create` y en el artículo devuelto.
- [ ] **Service:** validar `stock >= 0` en `Create`; ampliar `validateArticleFields` si aplica.
- [ ] **Handler:** `stock` en `articleBody` y en `CreateArticle`; `ErrInvalidStock` → **400**.
- [ ] **Tests:** `TestCreate_*` con stock en `article_service_test.go` (Arrange / Act / Assert).
- [ ] **Docs:** `CHANGELOG.md`.

---

## Definición de terminado (DoD)

- [ ] Criterios CA-1 a CA-4 cumplidos.
- [ ] `go build ./...` y `go test ./...` en verde.
- [ ] Sin regresiones en validaciones de `name`, `description` y `price` en `Create`.
- [ ] CHANGELOG actualizado.
- [ ] PR con descripción técnica (por ejemplo `/describir-pr`).

---

## Historias relacionadas (opcional)

| ID | Título |
|----|--------|
| HU-ART-002 | Stock en actualización (`PUT /articles/{id}`) |
| HU-ART-003 | Stock en listado (`GET /articles`) |
| HU-ART-004 | Detalle por id (`GET /articles/{id}`) |

---

## Notas para la demo con IA

1. Implementar `stock` solo en el flujo de **Create** (domain → repository → service → handler).
2. Tests con `/generar-tests` centrados en `ArticleService.Create`.
3. Changelog con `/actualizar-changelog`.

**Rama sugerida:** `feat/article-stock-on-create`
