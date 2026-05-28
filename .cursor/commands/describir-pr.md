### Objetivo
Generar una descripción técnica clara y profesional del Pull Request actual.

Explicar de forma resumida pero precisa:
qué cambia,
por qué se realizó el cambio,
cuál es el impacto técnico,
y cómo validar el comportamiento.

## Instrucciones
1. Analizá el diff completo ejecutando:   git diff main..HEAD
2. Usá exclusivamente el contenido del diff como fuente principal de verdad.
3. Identificá: funcionalidades agregadas, lógica modificada, refactors, correcciones de bugs, cambios de estructura, cambios de nombres, eliminaciones importantes, y posibles impactos colaterales.
4. Generá la descripción en formato Markdown con las siguientes secciones:

## Qué cambia
Explicá concretamente qué se modificó a nivel funcional y técnico.

## Por qué
Explicá el problema que resuelve o la necesidad del cambio.

## Detalles técnicos
Describí decisiones relevantes de implementación, arquitectura, validaciones, efectos secundarios o compatibilidad.

## Cómo probarlo
Indicá pasos claros y reproducibles para validar el cambio manualmente.
Evitá descripciones genéricas.

5. Sé específico respecto a: archivos afectados, comportamiento anterior vs nuevo, contratos modificados, endpoints, modelos, validaciones, queries, y cualquier cambio observable.
6. Si el diff no tiene suficiente contexto, inferí el propósito del cambio basándote en nombres de archivos, funciones y estructura del código, aclarando cualquier supuesto realizado.
8. La descripción debe estar orientada a reviewers técnicos y futuros mantenedores del proyecto.