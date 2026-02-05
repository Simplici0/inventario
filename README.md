# Inventario

Aplicación web ligera de gestión de inventario construida con Go, SQLite y HTMX.

## Requisitos

- [Go 1.22+](https://golang.org/dl/)
- GCC (o compatible) y `libsqlite3-dev` — el driver usa CGO para enlazar contra la librería del sistema.
  - **Debian/Ubuntu:** `sudo apt install -y gcc libsqlite3-dev`
  - **macOS (Homebrew):** `brew install sqlite`

## Correr localmente

```bash
# 1. Clonar el repositorio
git clone <url-del-repo>
cd inventario

# 2. Iniciar el servidor (CGO se activa automáticamente)
go run ./cmd/main.go
```

El servidor se levanta en [http://localhost:8080](http://localhost:8080).

La base de datos SQLite (`inventario.db`) se crea automáticamente en el directorio de ejecución al arrancar si no existe. Las tablas se crean automáticamente mediante migración al inicio.

## Estructura

```
inventario/
├── cmd/
│   └── main.go                 # Entry point: rutas y servidor
├── internal/
│   ├── db/
│   │   └── db.go               # Conexión SQLite y migraciones
│   ├── handler/
│   │   └── handler.go          # Handlers HTTP
│   └── sqlite/
│       └── sqlite.go           # Driver database/sql via CGO + libsqlite3
├── templates/
│   ├── base.html               # Layout base con HTMX
│   └── index.html              # Página principal
├── static/                     # Archivos estáticos (CSS, JS locales)
├── go.mod
└── README.md
```

## Tablas

- **products** — catálogo de productos.
- **stock_movements** — movimientos de entrada/salida de stock, referenciados a un producto.
