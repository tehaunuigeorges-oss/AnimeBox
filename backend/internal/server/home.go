package server

import (
	"log"
	"net/http"

	"backend/internal/api"
)

func handleHome(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := client.SeasonNow(r.Context())
		if err != nil {
			log.Printf("accueil : %v", err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		writeJSON(w, http.StatusOK, orEmpty(animes[:min(len(animes), 12)]))
	}
}
