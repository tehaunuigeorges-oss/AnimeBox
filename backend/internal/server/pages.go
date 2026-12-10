package server

import (
	"bytes"
	"context"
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
	mangaDetail    = parse("manga_detail.html", "manga_side.html")
	mangaList      = parse("collection.html", "manga_side.html")
	mangaSearch    = parse("search.html", "manga_side.html")
	searchPage     = parse("search.html")
	notFoundPage   = parse("notfound.html")
	aboutPage      = parse("about.html")
)

// parse assemble le gabarit commun avec les fichiers d'une page.
func parse(pages ...string) *template.Template {
	paths := []string{"templates/layout.html"}
	for _, page := range pages {
		paths = append(paths, "templates/"+page)
	}
	return template.Must(template.ParseFS(files, paths...))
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

func handleAbout(w http.ResponseWriter, r *http.Request) {
	render(w, aboutPage, http.StatusOK, nil)
}

type listFunc func(context.Context) ([]models.Anime, error)

type collectionData struct {
	Title    string
	Action   string // adresse du formulaire
	ItemPath string // début de l'adresse d'une fiche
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

func handleCollection(fetch listFunc, tmpl *template.Template, title, action, itemPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := fetch(r.Context())
		if err != nil {
			log.Printf("collection : %v", err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}

		q := r.URL.Query()
		year, _ := strconv.Atoi(q.Get("year")) 
		data := collectionData{
			Title:    title,
			Action:   action,
			ItemPath: itemPath,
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
		render(w, tmpl, http.StatusOK, data)
	}
}

// handleDetail affiche un anime ou un manga, selon la fonction fetch reçue.
func handleDetail(fetch func(context.Context, int) (models.Anime, error), tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			render(w, errorPage, http.StatusNotFound, "Page introuvable.")
			return
		}

		item, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			render(w, errorPage, http.StatusNotFound, "Page introuvable.")
			return
		}
		if err != nil {
			log.Printf("détail %s : %v", r.URL.Path, err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}
		render(w, tmpl, http.StatusOK, item)
	}
}

type searchData struct {
	Action   string
	ItemPath string
	Query   string
	Results []models.Anime
}

func handleSearch(client *api.Client, fetch listFunc, tmpl *template.Template, action, itemPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if showEasterEgg(w, r, client, query) {
			return
		}
		data := searchData{Query: query, Action: action, ItemPath: itemPath}
		if query != "" {
			animes, err := fetch(r.Context())
			if err != nil {
				log.Printf("recherche : %v", err)
				render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
				return
			}
			data.Results = catalog.Search(animes, query)
		}
		render(w, tmpl, http.StatusOK, data)
	}
}