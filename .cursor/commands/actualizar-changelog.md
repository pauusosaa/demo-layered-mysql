### Objetivo
Actualizar el archivo CHANGELOG.md agregando una nueva entrada clara, consistente y alineada con el formato histórico del proyecto.

Revisá los cambios de la rama actual utilizando: git diff main..HEAD
y también los mensajes de commits: git log main..HEAD --oneline

## Instrucciones
1. Abrí y analizá el archivo CHANGELOG.md existente antes de generar cambios.
2. Detectá: estructura utilizada, formato de versiones, estilo de redacción, convenciones de fechas, categorías existentes, nivel de detalle y tono general del changelog.
3. Agregá una nueva entrada al inicio del archivo respetando exactamente el formato ya utilizado por el proyecto.

4. Clasificá los cambios detectados utilizando únicamente estas categorías cuando corresponda: 
Added 
Changed
Fixed
Removed

5. Determiná la categoría basándote en el impacto funcional real del cambio, no en detalles internos de implementación.

6. Utilizá el diff y los mensajes de commits como fuentes complementarias: 
el diff representa la verdad técnica,
los commits ayudan a inferir intención y contexto.
