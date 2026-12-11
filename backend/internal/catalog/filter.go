package catalog

import (
	"maps"
	"slices"

	"backend/internal/models"
)

type Filters struct {
	Genre string `json:"genre"`
	Type  string `json:"type"`
	Year  int    `json:"year"`
}

func Filter(animes []models.Anime, f Filters) []models.Anime {
	var found []models.Anime
	for _, a := range animes {
		if f.Genre != "" && !hasGenre(a, f.Genre) {
			continue
		}
		if f.Type != "" && a.Type != f.Type {
			continue
		}
		if f.Year != 0 && a.Year != f.Year {
			continue
		}
		found = append(found, a)
	}
	return found
}

func hasGenre(a models.Anime, name string) bool {
	return slices.ContainsFunc(a.Genres, func(g models.Named) bool { return g.Name == name })
}

func Options(animes []models.Anime) (genres, types []string, years []int) {
	g, t, y := map[string]bool{}, map[string]bool{}, map[int]bool{}
	for _, a := range animes {
		for _, genre := range a.Genres {
			g[genre.Name] = true
		}
		if a.Type != "" {
			t[a.Type] = true
		}
		if a.Year != 0 {
			y[a.Year] = true
		}
	}
	return slices.Sorted(maps.Keys(g)), slices.Sorted(maps.Keys(t)), slices.Sorted(maps.Keys(y))
}
