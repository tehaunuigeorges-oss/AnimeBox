package server

import (
	"net/http"
	"time"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/favorites"
	"backend/internal/ratings"
)

func New(cfg config.Config) *http.Server {
	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes(api.New(cfg.APIURL), favorites.New("data/favorites.json"), ratings.New("data/ratings.json")),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
