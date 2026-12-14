package ratings

import (
	"path/filepath"
	"strings"
	"testing"

	"backend/internal/models"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return New(filepath.Join(t.TempDir(), "ratings.json"))
}

func TestValid(t *testing.T) {
	cases := []struct {
		rating float64
		review string
		want   bool
	}{
		{0.5, "", true},
		{3.5, "super", true},
		{5, "", true},
		{0, "", false},
		{5.5, "", false},
		{2.3, "", false},
		{-1, "", false},
		{3, strings.Repeat("a", MaxReview+1), false},
	}
	for _, c := range cases {
		if got := Valid(c.rating, c.review); got != c.want {
			t.Errorf("Valid(%v, %d car.) = %v, attendu %v", c.rating, len(c.review), got, c.want)
		}
	}
}

func TestSetGetReplace(t *testing.T) {
	s := newStore(t)
	anime := models.Anime{ID: 1, Title: "Cowboy Bebop"}

	if _, ok, err := s.Get("", 1); err != nil || ok {
		t.Fatalf("Get sur store vide = ok %v, err %v", ok, err)
	}
	if _, err := s.Set(anime, 4, "bien"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Set(anime, 5, "culte"); err != nil {
		t.Fatal(err)
	}
	e, ok, err := s.Get("", 1)
	if err != nil || !ok || e.Rating != 5 || e.Review != "culte" {
		t.Fatalf("Get = %+v, ok %v, err %v", e, ok, err)
	}
	if list, _ := s.List(); len(list) != 1 {
		t.Fatalf("la note doit être remplacée, pas dupliquée : %d entrées", len(list))
	}
}

func TestAnimeAndMangaShareID(t *testing.T) {
	s := newStore(t)
	if _, err := s.Set(models.Anime{ID: 7}, 3, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Set(models.Anime{ID: 7, Kind: "manga"}, 4.5, ""); err != nil {
		t.Fatal(err)
	}
	a, _, _ := s.Get("", 7)
	m, _, _ := s.Get("manga", 7)
	if a.Rating != 3 || m.Rating != 4.5 {
		t.Fatalf("anime %v, manga %v", a.Rating, m.Rating)
	}

	if err := s.Remove("manga", 7); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Get("manga", 7); ok {
		t.Error("le manga devrait être supprimé")
	}
	if _, ok, _ := s.Get("", 7); !ok {
		t.Error("l'anime ne doit pas être supprimé")
	}
}

func TestSetRejectsInvalid(t *testing.T) {
	s := newStore(t)
	if _, err := s.Set(models.Anime{ID: 1}, 2.3, ""); err != ErrInvalid {
		t.Fatalf("err = %v, attendu ErrInvalid", err)
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Fatal("rien ne doit être enregistré")
	}
}
