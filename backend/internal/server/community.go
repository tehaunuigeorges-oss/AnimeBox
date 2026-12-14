package server

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"backend/internal/api"
)

// handleCommunity renvoie les votes et les avis MyAnimeList d'un anime (kind "") ou d'un manga.
func handleCommunity(client *api.Client, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		data, err := client.Community(r.Context(), kind, id)
		if errors.Is(err, api.ErrNotFound) {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err != nil {
			log.Printf("communauté %s : %v", r.URL.Path, err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		writeJSON(w, http.StatusOK, data)
	}
}
