package server

import (
	"backend/internal/api"
	"backend/internal/favorites"
	"backend/internal/models"
	"backend/internal/ratings"
	"context"
	"log"
	"net/http"
)

func routes(client *api.Client, store *favorites.Store, rates *ratings.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleHome(client))
	// Côté anime
	mux.HandleFunc("GET /collection", handleCollection(client, "anime", client.TopAnime, "Collection"))
	mux.HandleFunc("GET /anime/{id}", handleDetail(client.Anime))
	mux.HandleFunc("GET /recherche", handleSearch(client, client.SearchAnime))

	// Côté manga
	mux.HandleFunc("GET /manga", handleCollection(client, "manga", client.TopManga, "Top manga"))
	mux.HandleFunc("GET /manga/{id}", handleDetail(client.Manga))
	mux.HandleFunc("GET /manga/recherche", handleSearch(client, client.SearchManga))

	// Favoris
	mux.HandleFunc("GET /favoris", handleFavorites(store))
	mux.HandleFunc("POST /favoris/{id}", handleAddFavorite(client.Anime, store))
	mux.HandleFunc("POST /favoris/{id}/supprimer", handleRemoveFavorite(store, ""))
	mux.HandleFunc("POST /manga/favoris/{id}", handleAddFavorite(client.Manga, store))
	mux.HandleFunc("POST /manga/favoris/{id}/supprimer", handleRemoveFavorite(store, "manga"))

	// Personnages et staff
	mux.HandleFunc("GET /anime/{id}/characters", handlePeople(func(ctx context.Context, id int) ([]models.Character, error) { return client.Characters(ctx, "", id) }))
	mux.HandleFunc("GET /anime/{id}/staff", handlePeople(client.Staff))
	mux.HandleFunc("GET /manga/{id}/characters", handlePeople(func(ctx context.Context, id int) ([]models.Character, error) {
		return client.Characters(ctx, "manga", id)
	}))

	// Communauté (Jikan)
	mux.HandleFunc("GET /anime/{id}/communaute", handleCommunity(client, ""))
	mux.HandleFunc("GET /manga/{id}/communaute", handleCommunity(client, "manga"))

	mux.HandleFunc("GET /notes", handleRatings(rates))
	mux.HandleFunc("GET /anime/{id}/note", handleGetRating(rates, ""))
	mux.HandleFunc("PUT /anime/{id}/note", handleSetRating(client.Anime, rates))
	mux.HandleFunc("DELETE /anime/{id}/note", handleRemoveRating(rates, ""))
	mux.HandleFunc("GET /manga/{id}/note", handleGetRating(rates, "manga"))
	mux.HandleFunc("PUT /manga/{id}/note", handleSetRating(client.Manga, rates))
	mux.HandleFunc("DELETE /manga/{id}/note", handleRemoveRating(rates, "manga"))

	mux.HandleFunc("/", handleNotFound)
	protection := http.NewCrossOriginProtection()
	if err := protection.AddTrustedOrigin(frontOrigin); err != nil {
		log.Fatal(err)
	}
	return logRequests(cors(protection.Handler(mux)))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "ressource introuvable")
}
