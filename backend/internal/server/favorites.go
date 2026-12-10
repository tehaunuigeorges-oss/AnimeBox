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

var favoritesPage = parse("favorites.html")

func handleFavorites(store *favorites.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List()
		if err != nil {
			favoritesError(w, err)
			return
		}
		render(w, favoritesPage, http.StatusOK, list)
	}
}

func handleAddFavorite(fetch func(context.Context, int) (models.Anime, error), store *favorites.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			render(w, errorPage, http.StatusNotFound, "Page introuvable.")
			return
		}
		anime, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			render(w, errorPage, http.StatusNotFound, "Page introuvable.")
			return
		}
		if err != nil {
			log.Printf("favori %d : %v", id, err)
			render(w, errorPage, http.StatusBadGateway, "Le service est indisponible, réessayez plus tard.")
			return
		}
		if err := store.Add(anime); err != nil {
			favoritesError(w, err)
			return
		}
		http.Redirect(w, r, "/favoris", http.StatusSeeOther)
	}
}

func handleRemoveFavorite(store *favorites.Store, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			render(w, errorPage, http.StatusNotFound, "Page introuvable.")
			return
		}
		if err := store.Remove(kind, id); err != nil {
			favoritesError(w, err)
			return
		}
		http.Redirect(w, r, "/favoris", http.StatusSeeOther)
	}
}

func favoritesError(w http.ResponseWriter, err error) {
	log.Printf("favoris : %v", err)
	render(w, errorPage, http.StatusInternalServerError, "Impossible d'accéder aux favoris.")
}