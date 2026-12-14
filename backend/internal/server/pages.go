package server

import (
	"backend/internal/api"
	"backend/internal/catalog"
	"backend/internal/models"
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

const unavailable = "Le service est indisponible, réessayez plus tard."

type listFunc func(context.Context) ([]models.Anime, error)
type searchFunc func(context.Context, string) ([]models.Anime, error)

type collectionData struct {
	Title   string          `json:"title"`
	Filters catalog.Filters `json:"filters"`
	Genres  []string        `json:"genres"`
	Types   []string        `json:"types"`
	Years   []int           `json:"years"`
	Page    catalog.Page    `json:"page"`
	Sizes   []int           `json:"sizes"`
}

func handleCollection(fetch listFunc, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := fetch(r.Context())
		if err != nil {
			log.Printf("collection : %v", err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}

		q := r.URL.Query()
		year, _ := strconv.Atoi(q.Get("year"))
		data := collectionData{
			Title:   title,
			Filters: catalog.Filters{Genre: q.Get("genre"), Type: q.Get("type"), Year: year},
		}
		genres, types, years := catalog.Options(animes)
		data.Genres, data.Types, data.Years = orEmpty(genres), orEmpty(types), orEmpty(years)

		number, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("per_page"))
		data.Page = catalog.Paginate(catalog.Filter(animes, data.Filters), number, size)
		data.Page.Items = orEmpty(data.Page.Items)
		data.Sizes = catalog.Sizes

		writeJSON(w, http.StatusOK, data)
	}
}

// handleDetail renvoie un anime ou un manga, selon la fonction fetch reçue.
func handleDetail(fetch func(context.Context, int) (models.Anime, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}

		item, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err != nil {
			log.Printf("détail %s : %v", r.URL.Path, err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		writeJSON(w, http.StatusOK, item)
	}
}

type searchData struct {
	Query   string         `json:"query"`
	Results []models.Anime `json:"results"`
}

func handleSearch(client *api.Client, search searchFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if showEasterEgg(w, r, client, query) {
			return
		}
		data := searchData{Query: query}
		if query != "" {
			results, err := search(r.Context(), query)
			if err != nil {
				log.Printf("recherche : %v", err)
				writeError(w, http.StatusBadGateway, unavailable)
				return
			}
			data.Results = results
		}
		data.Results = orEmpty(data.Results)
		writeJSON(w, http.StatusOK, data)
	}
}
