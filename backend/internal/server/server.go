package server

import (
	"net/http"
	"time"
	"backend/internal/config"
)

func New(cfg config.Config) *http.Server {
	return &http.Server{
		Addr: 					":" + cfg.Port,
		Handler: 				routes(),
		ReadHeaderTimeout:		5 * time.Second,
		ReadTimeout: 			10 * time.Second,
		WriteTimeout:			30 * time.Second,
		IdleTimeout: 			60 * time.Second,		
	}
}