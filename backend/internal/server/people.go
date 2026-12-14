package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"backend/internal/api"
)

// handlePeople renvoie une liste (personnages ou staff) d'un anime ou d'un manga.
func handlePeople[T any](fetch func(context.Context, int) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		list, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err != nil {
			log.Printf("%s : %v", r.URL.Path, err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		writeJSON(w, http.StatusOK, orEmpty(list))
	}
}
