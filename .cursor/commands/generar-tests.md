### Objetivo
Detectar cambios relevantes en el código y generar tests unitarios consistentes con la arquitectura, estilo y convenciones existentes del proyecto.

Analizá el diff de la rama actual utilizando:
git diff main..HEAD

## Instrucciones

1. Identificá: funciones nuevas, métodos modificados, lógica agregada, cambios de comportamiento, validaciones nuevas, manejo de errores incorporado, y módulos afectados por el diff.
2. Antes de generar tests: inspeccioná los tests existentes del proyecto, detectá el framework utilizado, analizá naming conventions, organización de carpetas, patrones de mocks, helpers reutilizables, setup compartido, y estilo general del equipo.
3. Generá únicamente los tests necesarios para cubrir los cambios introducidos por el diff.
4. No generes tests redundantes ni dupliques cobertura ya existente.
5. Si el archivo de test no existe: crealo automáticamente, respetando la estructura del proyecto, utilizando el sufijo _test.go, y manteniendo el mismo package y organización que el resto del módulo.
6. Cada test generado debe cubrir: caso feliz, casos borde, validaciones, manejo de errores y comportamiento esperado ante inputs inválidos
7. Priorizá: claridad, mantenibilidad, bajo acoplamiento,y facilidad de lectura.
8. Reutilizá helpers, mocks, builders, o utilidades existentes siempre que sea posible.
9. Si detectás patrones existentes en el proyecto (por ejemplo table-driven tests en Go), seguí exactamente el mismo enfoque.
10. Evitá: mocks innecesarios, lógica compleja dentro del test, sleeps, dependencias reales externas y assertions débiles o ambiguas.
11. Si una función depende de interfaces o servicios externos: mockeá únicamente los límites externos, manteniendo el comportamiento interno real bajo prueba.
12. Generá código listo para ejecutarse, compilar y ser integrado directamente en el proyecto.
13. Basate únicamente en el diff y en la estructura real del proyecto. No inventes comportamiento que no exista en el código.
