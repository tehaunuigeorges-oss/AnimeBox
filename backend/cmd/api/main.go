package main 

import (
	"log"
	"backend/internal/config"
	"backend/internal/server"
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