package server

import (
	"log"
	"net/http"
	"backend/internal/api"
	"backend/internal/favorites"
)
func routes(client *api.Client, store *favorites.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleHome(client))
	// Côté anime
	mux.HandleFunc("GET /collection", handleCollection(client.TopAnime, collectionPage, "Collection", "/collection", "/anime"))
	mux.HandleFunc("GET /anime/{id}", handleDetail(client.Anime, detailPage))
	mux.HandleFunc("GET /recherche", handleSearch(client, client.TopAnime, searchPage, "/recherche", "/anime"))

	// Côté manga
	mux.HandleFunc("GET /manga", handleCollection(client.TopManga, mangaList, "Top manga", "/manga", "/manga"))
	mux.HandleFunc("GET /manga/{id}", handleDetail(client.Manga, mangaDetail))
	mux.HandleFunc("GET /manga/recherche", handleSearch(client, client.TopManga, mangaSearch, "/manga/recherche", "/manga"))

	mux.HandleFunc("GET /a-propos", handleAbout)

	// Favoris
	mux.HandleFunc("GET /favoris", handleFavorites(store))
	mux.HandleFunc("POST /favoris/{id}", handleAddFavorite(client.Anime, store))
	mux.HandleFunc("POST /favoris/{id}/supprimer", handleRemoveFavorite(store, ""))
	mux.HandleFunc("POST /manga/favoris/{id}", handleAddFavorite(client.Manga, store))
	mux.HandleFunc("POST /manga/favoris/{id}/supprimer", handleRemoveFavorite(store, "manga"))
	mux.HandleFunc("GET /", handleNotFound)
	return logRequests(http.NewCrossOriginProtection().Handler(mux))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	render(w, errorPage, http.StatusNotFound, "Cette page n'existe pas.")
	render(w, notFoundPage, http.StatusNotFound, nil)
}
