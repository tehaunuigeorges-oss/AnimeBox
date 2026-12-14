package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"backend/internal/api"
	"backend/internal/models"
	"backend/internal/ratings"
)

func handleRatings(store *ratings.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List()
		if err != nil {
			ratingsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, orEmpty(list))
	}
}

func handleGetRating(store *ratings.Store, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := ratingID(w, r)
		if !ok {
			return
		}
		e, found, err := store.Get(kind, id)
		if err != nil {
			ratingsError(w, err)
			return
		}
		if !found {
			writeError(w, http.StatusNotFound, "pas de note")
			return
		}
		writeJSON(w, http.StatusOK, e)
	}
}

func handleSetRating(fetch func(context.Context, int) (models.Anime, error), store *ratings.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := ratingID(w, r)
		if !ok {
			return
		}
		var body struct {
			Rating float64 `json:"rating"`
			Review string  `json:"review"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !ratings.Valid(body.Rating, body.Review) {
			writeError(w, http.StatusBadRequest, "La note doit aller de 0,5 à 5 par pas de 0,5.")
			return
		}
		item, err := fetch(r.Context(), id)
		if errors.Is(err, api.ErrNotFound) {
			writeError(w, http.StatusNotFound, "introuvable")
			return
		}
		if err != nil {
			log.Printf("note %d : %v", id, err)
			writeError(w, http.StatusBadGateway, unavailable)
			return
		}
		e, err := store.Set(item, body.Rating, body.Review)
		if err != nil {
			ratingsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, e)
	}
}

func handleRemoveRating(store *ratings.Store, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := ratingID(w, r)
		if !ok {
			return
		}
		if err := store.Remove(kind, id); err != nil {
			ratingsError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func ratingID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "introuvable")
		return 0, false
	}
	return id, true
}

func ratingsError(w http.ResponseWriter, err error) {
	log.Printf("notes : %v", err)
	writeError(w, http.StatusInternalServerError, "Impossible d'accéder aux notes.")
}
