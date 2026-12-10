package server

import (
	"log"
	"net/http"
	"strings"

	"backend/internal/api"
	"backend/internal/models"
)

const (
	firstFlag = "animebox{undertaker}"
	finalFlag = "animebox{gear5}"
)

var favoritePicks = []struct {
	ID   int
	Word string
}{
	{41457, "Une histoire de guerre qui refuse d'oublier ceux qu'on efface."},
	{21, "La plus longue des aventures, et on ne s'en lasse pas."},
}

var (
	easterPage = parse("easter.html")
	picksPage  = parse("picks.html")
)

type pick struct {
	Anime models.Anime
	Word  string
}


func showEasterEgg(w http.ResponseWriter, r *http.Request, client *api.Client, query string) bool {
	switch strings.ToLower(query) {
	case firstFlag:
		render(w, easterPage, http.StatusOK, nil)
	case finalFlag:
		render(w, picksPage, http.StatusOK, loadPicks(r, client))
	default:
		return false
	}
	return true
}


func loadPicks(r *http.Request, client *api.Client) []pick {
	var picks []pick
	for _, p := range favoritePicks {
		anime, err := client.Anime(r.Context(), p.ID)
		if err != nil {
			log.Printf("coup de cœur %d : %v", p.ID, err)
			continue
		}
		picks = append(picks, pick{Anime: anime, Word: p.Word})
	}
	return picks
}