1. \*\*G01 · Tipos, valores cero, punteros y \`nil\`.\*\* Distinguir un valor de su dirección y reconocer cuándo una desreferencia provoca un \`panic\`.
2. \*\*G02 · Condiciones, bucles y límites.\*\* Revisar \`continue\`, \`break\`, \`return\`, acumuladores y límites inclusivos o exclusivos.
3. \*\*G03 · Maps y deduplicación.\*\* Detectar claves ausentes, escrituras en un map \`nil\` y errores al elegir una clave única.
4. \*\*G04 · Slices, structs y copias.\*\* Entender qué modifica \`append\`, qué copia \`range\` y cuándo se comparte la memoria.
5. \*\*G05 · Errores y contratos de funciones.\*\* Revisar errores ignorados o sobrescritos, su propagación y el uso de \`errors.Is\`.
6. \*\*G06 · HTTP, JSON y validación.\*\* Distinguir campos omitidos de valores cero y verificar códigos HTTP y respuestas.
7. \*\*G07 · Archivos y recursos.\*\* Revisar cuándo se cierran archivos y respuestas HTTP, y cómo proteger datos si falla una escritura.
8. \*\*G08 · Autorización y acceso a datos.\*\* Comprobar quién puede acceder a cada recurso y cómo se validan las rutas de archivos.
9. \*\*G09 · Goroutines y estado compartido.\*\* Identificar accesos concurrentes a maps, slices o contadores y revisar cómo se sincronizan.
10. \*\*G10 · \`WaitGroup\`, canales y paralelismo limitado.\*\* Revisar bloqueos, cierre de canales y límites de tareas simultáneas.
11. \*\*G11 · Contexto, tiempos de espera y cancelación.\*\* Seguir cómo se propaga \`context.Context\` y qué trabajo debe detenerse cuando se cancela una petición.
12. \*\*G12 · Persistencia y estados de una operación.\*\* Revisar transacciones, fallos parciales, reintentos y operaciones duplicadas.
13. \*\*G13 · Pruebas que demuestran un fallo.\*\* Elegir el caso mínimo que reproduce un problema y usar herramientas como \`httptest\` y \`go test -race\`.