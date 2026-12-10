package main

import (
	"backend/internal/config"
	"backend/internal/server"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	srv := server.New(cfg)

	log.Printf("serveur sur http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
