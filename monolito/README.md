# Monolito de inventario en Go

Una API de laboratorio en Go para practicar arquitectura hexagonal en un solo ejecutable.

1. [`inventory.Handler`](internal/inventory/handler.go) declara los casos de uso que invoca y traduce las peticiones y respuestas con los [DTO HTTP](internal/inventory/handler/dto.go).
2. [`inventory.UseCases`](internal/inventory/usecases.go) define las operaciones del inventario y el puerto `Repository` que consume. El [dominio](internal/inventory/usecases/item.go) define `Item` y sus reglas.
3. [`inventory.MySQLRepository`](internal/inventory/mysql.go) implementa `Repository` y convierte su [modelo SQL](internal/inventory/mysql/model.go) al tipo de dominio.
4. [Arranque](cmd/main.go). Conecta el repositorio MySQL con los casos de uso y el handler HTTP. La [configuración inicial](cmd/config.go) lee las variables de entorno y define los valores predeterminados.

## Probarlo en local

Para ejecutar la API fuera de Docker, usá Go 1.22.3 o posterior, prepará una base MySQL con `init.sql` y configurá `MYSQL_PASSWORD`. Por defecto, la API busca MySQL en `127.0.0.1:3306`. Podés ajustar `MYSQL_HOST`, `MYSQL_PORT`, `MYSQL_USER` y `MYSQL_DATABASE`.

```sh
go run ./cmd
```

La API escucha en `http://127.0.0.1:8080`. Las rutas `/items` y `/mysql/items` acceden al mismo inventario en MySQL.

```sh
# Crear un ítem
curl -sS -X POST http://127.0.0.1:8080/items \
  -H 'Content-Type: application/json' \
  -d '{"code":"ITEM001","title":"Cuaderno","price":29.99,"stock":50}'

# Listar el inventario
curl -sS http://127.0.0.1:8080/items

# Actualizar el ítem 1
curl -sS -X PUT http://127.0.0.1:8080/items/1 \
  -H 'Content-Type: application/json' \
  -d '{"code":"ITEM001","title":"Cuaderno","price":29.99,"stock":40}'

# Borrar el ítem 1
curl -sS -X DELETE http://127.0.0.1:8080/items/1
```

`code` y `title` son obligatorios. El servidor asigna el ID y las fechas. El listado devuelve un objeto indexado por ID, o `{}` cuando está vacío. Pasá el ID de la URL y todos los campos editables en cada `PUT`. Actualizar o borrar un ID inexistente devuelve `404`.

## Desarrollo con Docker

Detené la API local antes de levantar el entorno de desarrollo con Make.

```sh
make up
```

`make up` inicia la API, MySQL y phpMyAdmin. `make down` detiene los servicios y conserva los datos de MySQL.

Al guardar código Go, Air recompila y reinicia la API automáticamente. La primera compilación llena la caché de Go y las siguientes la reutilizan.

MySQL inicializa la tabla automáticamente al crear el volumen.

## Pruebas

```sh
go test -race ./...
```
