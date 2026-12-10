package server

import (
	"net/http"
	"time"
	"backend/internal/config"
	"backend/internal/api"
)

func New(cfg config.Config) *http.Server {
	return &http.Server{
		Addr: 					":" + cfg.Port,
		Handler: 				routes(api.New(cfg.APIURL)),
		ReadHeaderTimeout:		5 * time.Second,
		ReadTimeout: 			10 * time.Second,
		WriteTimeout:			30 * time.Second,
		IdleTimeout: 			60 * time.Second,		
	}
}