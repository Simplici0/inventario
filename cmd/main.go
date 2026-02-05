package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"github.com/Simplici0/inventario/internal/db"
	"github.com/Simplici0/inventario/internal/handler"
)

func main() {
	conn, err := db.Init("inventario.db")
	if err != nil {
		log.Fatal("error inicializando base de datos:", err)
	}
	defer conn.Close()

	tmpl, err := template.ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		log.Fatal("error cargando templates:", err)
	}

	app := &handler.App{
		DB:        conn,
		Templates: tmpl,
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", app.Index)

	log.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
