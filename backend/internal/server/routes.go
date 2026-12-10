package server

import (
	"fmt"
	"log"
	"net/http"
	"backend/internal/api"
)

func routes(client *api.Client) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleHome)
	mux.HandleFunc("GET /collection", handleCollection(client))
	mux.HandleFunc("GET /anime/{id}", handleAnime(client))
	mux.HandleFunc("GET /recherche", handleSearch(client))
	return logRequests(mux)
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "AnimeBox")
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
