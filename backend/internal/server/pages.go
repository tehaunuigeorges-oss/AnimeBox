package server

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"

	"backend/internal/api"
)

//go:embed templates/*.html
var files embed.FS

var (
	collectionPage = parse("collection.html")
	errorPage      = parse("error.html")
)

func parse(page string) *template.Template {
	return template.Must(template.ParseFS(files, "templates/layout.html", "templates/"+page))
}

func render(w http.ResponseWriter, tmpl *template.Template, status int, data any) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("template : %v", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func handleCollection(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := client.TopAnime(r.Context())
		if err != nil {
			log.Printf("collection : %v", err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}
		render(w, collectionPage, http.StatusOK, animes)
	}
}