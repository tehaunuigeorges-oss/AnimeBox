package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port   string
	APIURL string
}

func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return Config{}, fmt.Errorf("PORT invalide : %w", err)
	}
	if n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("PORT invalide : %d n'est pas compris entre 1 et 65535", n)
	}
	apiURL := strings.TrimSpace(os.Getenv("API_URL"))
	if apiURL == "" {
		apiURL = "https://vmi2872566.tailfb9355.ts.net/v4"
	}
	return Config{Port: port, APIURL: apiURL}, nil
}
