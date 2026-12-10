package catalog

import (
	"testing"

	"backend/internal/models"
)

func sample() []models.Anime {
	return []models.Anime{
		{ID: 1, Title: "Naruto", Type: "TV", Year: 2002, Genres: []models.Named{{Name: "Action"}}, Studios: []models.Named{{Name: "Pierrot"}}},
		{ID: 2, Title: "Your Name", TitleEnglish: "Your Name.", Type: "Movie", Year: 2016, Genres: []models.Named{{Name: "Romance"}}},
		{ID: 3, Title: "Bleach", Type: "TV", Year: 2004, Genres: []models.Named{{Name: "Action"}}, Studios: []models.Named{{Name: "Pierrot"}}},
		{ID: 4, Title: "One Piece", Type: "Manga", Authors: []models.Named{{Name: "Oda, Eiichiro"}}},
	}
}

func ids(animes []models.Anime) []int {
	var out []int
	for _, a := range animes {
		out = append(out, a.ID)
	}
	return out
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSearch(t *testing.T) {
	tests := []struct {
		query string
		want  []int
	}{
		{"naruto", []int{1}},     // titre, sans tenir compte de la casse
		{"your name.", []int{2}}, // titre anglais
		{"pierrot", []int{1, 3}}, // studio
		{"oda", []int{4}},        // auteur
		{"zzz", nil},             // aucun résultat
	}
	for _, tt := range tests {
		if got := ids(Search(sample(), tt.query)); !equal(got, tt.want) {
			t.Errorf("Search(%q) = %v, veut %v", tt.query, got, tt.want)
		}
	}
}

func TestFilterCumulable(t *testing.T) {
	tests := []struct {
		name string
		f    Filters
		want []int
	}{
		{"sans filtre", Filters{}, []int{1, 2, 3, 4}},
		{"genre", Filters{Genre: "Action"}, []int{1, 3}},
		{"genre et type", Filters{Genre: "Action", Type: "TV"}, []int{1, 3}},
		{"genre, type et année", Filters{Genre: "Action", Type: "TV", Year: 2004}, []int{3}},
		{"aucun résultat", Filters{Genre: "Romance", Type: "TV"}, nil},
	}
	for _, tt := range tests {
		if got := ids(Filter(sample(), tt.f)); !equal(got, tt.want) {
			t.Errorf("%s : %v, veut %v", tt.name, got, tt.want)
		}
	}
}

func TestPaginate(t *testing.T) {
	many := make([]models.Anime, 25)
	for i := range many {
		many[i].ID = i + 1
	}

	p := Paginate(many, 2, 10)
	if p.Number != 2 || p.Total != 3 || len(p.Items) != 10 || p.Items[0].ID != 11 {
		t.Errorf("page 2 de 10 : %+v", p)
	}

	p = Paginate(many, 3, 10)
	if len(p.Items) != 5 {
		t.Errorf("dernière page : %d éléments, veut 5", len(p.Items))
	}

	// Valeurs invalides : taille ramenée à 10, page ramenée dans les bornes.
	p = Paginate(many, 99, 7)
	if p.Size != 10 || p.Number != 3 {
		t.Errorf("valeurs invalides : taille %d page %d", p.Size, p.Number)
	}
	p = Paginate(many, -1, 30)
	if p.Number != 1 || p.Total != 1 || len(p.Items) != 25 {
		t.Errorf("30 par page : %+v", p)
	}

	p = Paginate(nil, 1, 10)
	if p.Total != 1 || len(p.Items) != 0 {
		t.Errorf("liste vide : %+v", p)
	}
}
