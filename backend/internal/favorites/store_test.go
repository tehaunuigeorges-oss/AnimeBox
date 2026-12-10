package favorites

import (
	"path/filepath"
	"testing"

	"backend/internal/models"
)

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "favorites.json")
	s := New(path)

	// Fichier absent : liste vide, pas d'erreur.
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Fatalf("liste initiale : %v %v", list, err)
	}

	anime := models.Anime{ID: 1, Title: "Naruto"}
	manga := models.Anime{ID: 1, Title: "Naruto", Kind: "manga"}
	for _, a := range []models.Anime{anime, anime, manga} {
		if err := s.Add(a); err != nil {
			t.Fatal(err)
		}
	}

	// Persistance : un nouveau store relit le même fichier.
	list, err := New(path).List()
	if err != nil || len(list) != 2 {
		t.Fatalf("après ajouts (doublon ignoré) : %d favoris, %v", len(list), err)
	}

	// Retirer l'anime ne retire pas le manga qui a le même identifiant.
	if err := s.Remove("", 1); err != nil {
		t.Fatal(err)
	}
	list, _ = s.List()
	if len(list) != 1 || list[0].Kind != "manga" {
		t.Fatalf("après suppression : %+v", list)
	}
}
