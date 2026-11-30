# Monolito de inventario en Go

Una API HTTP de inventario en un solo ejecutable, organizada con arquitectura hexagonal.

1. [Casos de uso](internal/inventory/usecases.go). Crear, listar, actualizar y borrar ítems. El servicio declara la interfaz `Repository` con las operaciones de persistencia que necesita.
2. [Adaptadores](internal/inventory/adapters). El adaptador HTTP declara la interfaz con los casos de uso que invoca. Memoria y MySQL implementan `Repository`.
3. [Arranque](main.go). Elige el almacenamiento y conecta el adaptador HTTP con los casos de uso.

## Probarlo en local

Con Go 1.22.3 o posterior, ejecutá:

```sh
go run .
```

La API escucha en `http://127.0.0.1:8080`. Los datos se guardan en memoria y se reinician al detener el proceso.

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

## Guardar los datos en MySQL

Detené la API local y arrancá Docker Compose:

```sh
docker compose up --build
```

Al guardar código Go, Air recompila y reinicia la API automáticamente. La primera compilación llena la caché de Go y las siguientes usan esa caché. Para ejecutar directamente el binario de la imagen, usá `docker compose -f docker-compose.yml up --build`.

La API queda en la misma dirección. MySQL inicializa la tabla automáticamente y conserva los datos en un volumen. Si ya tenés una base inicializada con `init.sql`, podés usarla configurando `MYSQL_HOST` y `MYSQL_PASSWORD` antes de ejecutar Go. También podés ajustar `MYSQL_PORT`, `MYSQL_USER` y `MYSQL_DATABASE`. La guía de MySQL detalla los valores predeterminados. [Configuración de MySQL](doc/mysql/implementacion.md)

## Pruebas

```sh
go test -race ./...
```
