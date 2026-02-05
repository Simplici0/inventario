package db

import (
	"database/sql"

	_ "github.com/Simplici0/inventario/internal/sqlite"
)

// Init abre la conexión SQLite y ejecuta las migraciones.
// El archivo se crea automáticamente si no existe.
func Init(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	conn.Exec("PRAGMA foreign_keys = ON")

	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

func migrate(conn *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS products (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			name        TEXT    NOT NULL,
			description TEXT,
			price       REAL    NOT NULL DEFAULT 0,
			created_at  TEXT    NOT NULL DEFAULT (datetime('now')),
			updated_at  TEXT    NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS stock_movements (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id    INTEGER NOT NULL,
			movement_type TEXT    NOT NULL CHECK(movement_type IN ('in', 'out')),
			quantity      INTEGER NOT NULL CHECK(quantity > 0),
			reason        TEXT,
			created_at    TEXT    NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
	}

	for _, stmt := range statements {
		if _, err := conn.Exec(stmt); err != nil {
			return err
		}
	}

	return nil
}
