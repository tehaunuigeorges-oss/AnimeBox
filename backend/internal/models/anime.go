package models

type Image struct {
	ImageURL      string `json:"image_url"`
	LargeImageURL string `json:"large_image_url"`
}

type Images struct {
	JPG Image `json:"jpg"`
}
type Named struct {
	ID   int    `json:"mal_id"`
	Name string `json:"name"`
}

type Anime struct {
	ID           int     `json:"mal_id"`
	Title        string  `json:"title"`
	TitleEnglish string  `json:"title_english"`
	Images       Images  `json:"images"`
	Type         string  `json:"type"`
	Episodes     int     `json:"episodes"`
	Status       string  `json:"status"`
	Score        float64 `json:"score"`
	Year         int     `json:"year"`
	Synopsis     string  `json:"synopsis"`
	Genres       []Named `json:"genres"`
	Studios      []Named `json:"studios"`

	// Champs remplis seulement pour les mangas.
	Chapters  int     `json:"chapters"`
	Volumes   int     `json:"volumes"`
	Authors   []Named `json:"authors"`
	Published struct {
		Prop struct {
			From struct {
				Year int `json:"year"`
			} `json:"from"`
		} `json:"prop"`
	} `json:"published"`

	// Kind vaut "manga" pour un manga et reste vide pour un anime.
	Kind string `json:"kind,omitempty"`
}

type AnimeList struct {
	Data []Anime `json:"data"`
}

type AnimeDetail struct {
	Data Anime `json:"data"`
}
