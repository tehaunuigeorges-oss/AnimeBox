package server

import (
	"backend/internal/api"
	"backend/internal/catalog"
	"backend/internal/models"
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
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


func handleCollection(client *api.Client, kind string, fetchTop listFunc, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		year, _ := strconv.Atoi(q.Get("year"))
		number, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("per_page"))
		if !slices.Contains(catalog.Sizes, size) {
			size = catalog.Sizes[0]
		}
		filters := catalog.Filters{Genre: q.Get("genre"), Type: q.Get("type"), Year: year}

		genres, err := client.Genres(r.Context(), kind)
		if err != nil {
			log.Printf("collection (genres) : %v", err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}

		data := collectionData{
			Title:   title,
			Filters: filters,
			Genres:  genreNames(genres),
			Types:   typeLabels(kind),
			Years:   yearRange(),
			Sizes:   catalog.Sizes,
		}

		if filters == (catalog.Filters{}) {

			animes, err := fetchTop(r.Context())
			if err != nil {
				log.Printf("collection : %v", err)
				writeError(w, http.StatusBadGateway, unavailable)
				return
			}
			data.Page = catalog.Paginate(animes, number, size)
		} else {
			data.Page = browse(r.Context(), client, kind, filters, genres, number, size, w)
			if data.Page.Number == 0 {
				return 
			}
		}

		data.Page.Items = orEmpty(data.Page.Items)
		writeJSON(w, http.StatusOK, data)
	}
}


func browse(ctx context.Context, client *api.Client, kind string, f catalog.Filters,
	genres []models.Named, number, size int, w http.ResponseWriter) catalog.Page {

	limit := min(size, 25) 
	empty := catalog.Page{Items: []models.Anime{}, Number: 1, Size: limit, Total: 1}

	bf := api.BrowseFilters{Year: f.Year, Page: max(number, 1), Limit: limit}
	if f.Genre != "" {
		bf.GenreID = genreID(genres, f.Genre)
		if bf.GenreID == 0 {
			return empty 
		}
	}
	if f.Type != "" {
		bf.Type = typeValue(kind, f.Type)
		if bf.Type == "" {
			return empty
		}
	}

	res, err := client.Browse(ctx, kind, bf)
	if err != nil {
		log.Printf("collection (recherche avancée) : %v", err)
		writeError(w, http.StatusBadGateway, unavailable)
		return catalog.Page{}
	}
	return catalog.Page{
		Items:  res.Items,
		Number: min(bf.Page, res.TotalPages),
		Size:   limit,
		Total:  res.TotalPages,
	}
}

func genreNames(genres []models.Named) []string {
	names := make([]string, 0, len(genres))
	for _, g := range genres {
		names = append(names, g.Name)
	}
	slices.Sort(names)
	return names
}

func genreID(genres []models.Named, name string) int {
	for _, g := range genres {
		if g.Name == name {
			return g.ID
		}
	}
	return 0
}

func typeLabels(kind string) []string {
	var labels []string
	for _, t := range api.Types(kind) {
		labels = append(labels, t.Label)
	}
	return labels
}

func typeValue(kind, label string) string {
	for _, t := range api.Types(kind) {
		if t.Label == label {
			return t.Value
		}
	}
	return ""
}


func yearRange() []int {
	var years []int
	for y := 1960; y <= time.Now().Year()+1; y++ {
		years = append(years, y)
	}
	return years
}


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