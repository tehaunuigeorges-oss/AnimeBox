package catalog

import (
	"slices"
	"strings"

	"backend/internal/models"
)

func Search(animes []models.Anime, query string) []models.Anime {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return animes
	}

	var found []models.Anime
	for _, a := range animes {
		if matches(a, query) {
			found = append(found, a)
		}
	}
	return found
}

func matches(a models.Anime, query string) bool {
	if contains(a.Title, query) || contains(a.TitleEnglish, query) {
		return true
	}
	for _, s := range slices.Concat(a.Studios, a.Authors) {
		if contains(s.Name, query) {
			return true
		}
	}
	return false
}

func contains(text, query string) bool {
	return strings.Contains(strings.ToLower(text), query)
}
