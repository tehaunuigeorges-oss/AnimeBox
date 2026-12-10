package server

import (
	"log"
	"net/http"

	"backend/internal/api"
)

var homePage = parse("home.html")

func handleHome(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		animes, err := client.SeasonNow(r.Context())
		if err != nil {
			log.Printf("accueil : %v", err)
		}
		render(w, homePage, http.StatusOK, animes[:min(len(animes), 12)])
	}
}
