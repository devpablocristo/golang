# Conexión a MySQL

Docker Compose crea la base, el usuario y la tabla `items` en el primer arranque con un volumen vacío. El servicio Go espera a que MySQL pueda consultar la tabla.

Para conectar el ejecutable a una instancia existente, aplicá [el esquema](../../init.sql) en la base elegida. Configurá `MYSQL_HOST` y `MYSQL_PASSWORD`. Los valores predeterminados para `MYSQL_PORT`, `MYSQL_USER` y `MYSQL_DATABASE` son `3306`, `api_user` e `inventory`. El perfil opcional `tools` agrega phpMyAdmin en `http://127.0.0.1:8081` cuando ejecutás `docker compose --profile tools up --build`.

El [adaptador MySQL](../../internal/inventory/adapters/mysql/store.go) implementa el puerto de persistencia. Usa `database/sql`, comprueba la conexión al arrancar y lleva el contexto de cada petición HTTP hasta la consulta.
