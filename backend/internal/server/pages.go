package server

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"errors"
	"strconv"
	"strings"
	"backend/internal/catalog"
	"backend/internal/models"
	"backend/internal/api"
	"maps"
	"net/url"
)

//go:embed templates/*.html
var files embed.FS

var (
	collectionPage = parse("collection.html")
	errorPage      = parse("error.html")
	detailPage     = parse("detail.html")
	searchPage     = parse("search.html")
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

type collectionData struct {
	Filters catalog.Filters
	Genres  []string
	Types   []string
	Years   []int
	Page    catalog.Page
	Sizes   []int
	PrevURL string
	NextURL string 
}

func pageURL(q url.Values, page int) string {
	values := maps.Clone(q)
	values.Set("page", strconv.Itoa(page))
	return "?" + values.Encode()
}

func handleCollection(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := client.TopAnime(r.Context())
		if err != nil {
			log.Printf("collection : %v", err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}

		q := r.URL.Query()
		year, _ := strconv.Atoi(q.Get("year")) 
		data := collectionData{
			Filters: catalog.Filters{Genre: q.Get("genre"), Type: q.Get("type"), Year: year},
		}
		data.Genres, data.Types, data.Years = catalog.Options(animes)
			number, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("per_page"))
		data.Page = catalog.Paginate(catalog.Filter(animes, data.Filters), number, size)
		data.Sizes = catalog.Sizes
		if data.Page.Number > 1 {
			data.PrevURL = pageURL(q, data.Page.Number-1)
		}
		if data.Page.Number < data.Page.Total {
			data.NextURL = pageURL(q, data.Page.Number+1)
		}
		render(w, collectionPage, http.StatusOK, data)
	}
}

func handleAnime(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			render(w, errorPage, http.StatusNotFound, "Anime introuvable.")
			return
		}

		anime, err := client.Anime(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			render(w, errorPage, http.StatusNotFound, "Anime introuvable.")
			return
		}
		if err != nil {
			log.Printf("anime %d : %v", id, err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}
		render(w, detailPage, http.StatusOK, anime)
	}
}

type searchData struct {
	Query   string
	Results []models.Anime
}

func handleSearch(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		data := searchData{Query: query}

		if query != "" {
			animes, err := client.TopAnime(r.Context())
			if err != nil {
				log.Printf("recherche : %v", err)
				render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
				return
			}
			data.Results = catalog.Search(animes, query)
		}
		render(w, searchPage, http.StatusOK, data)
	}
}