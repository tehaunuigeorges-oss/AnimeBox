package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"backend/internal/api"
	"backend/internal/favorites"
	"backend/internal/models"
)

func handleFavorites(store *favorites.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List()
		if err != nil {
			favoritesError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, orEmpty(list))
	}
}

func handleAddFavorite(fetch func(context.Context, int) (models.Anime, error), store *favorites.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		anime, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err != nil {
			log.Printf("favori %d : %v", id, err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		if err := store.Add(anime); err != nil {
			favoritesError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, anime)
	}
}

func handleRemoveFavorite(store *favorites.Store, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err := store.Remove(kind, id); err != nil {
			favoritesError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func favoritesError(w http.ResponseWriter, err error) {
	log.Printf("favoris : %v", err)
	writeError(w, http.StatusInternalServerError, "Impossible d'accéder aux favoris.")
}
