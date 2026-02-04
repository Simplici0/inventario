package handler

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
)

// App agrupa las dependencias compartidas por los handlers.
type App struct {
	DB        *sql.DB
	Templates *template.Template
}

func (a *App) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.Templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		log.Println("error rendering index:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
