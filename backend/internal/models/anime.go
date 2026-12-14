package models

type Image struct {
	ImageURL      string `json:"image_url"`
	SmallImageURL string `json:"small_image_url"`
	LargeImageURL string `json:"large_image_url"`
}

type Images struct {
	JPG  Image `json:"jpg"`
	WebP Image `json:"webp"`
}

type Named struct {
	ID   int    `json:"mal_id"`
	Name string `json:"name"`
}

type Trailer struct {
	YoutubeID string `json:"youtube_id"`
	URL       string `json:"url"`
	EmbedURL  string `json:"embed_url"`
}

type Title struct {
	Type  string `json:"type"`
	Title string `json:"title"`
}

type Aired struct {
	From   string `json:"from"`
	To     string `json:"to"`
	String string `json:"string"`
}

type Anime struct {
	ID            int      `json:"mal_id"`
	URL           string   `json:"url"`
	Images        Images   `json:"images"`
	Trailer       Trailer  `json:"trailer"`
	Approved      bool     `json:"approved"`
	Titles        []Title  `json:"titles"`
	Title         string   `json:"title"`
	TitleEnglish  string   `json:"title_english"`
	TitleJapanese string   `json:"title_japanese"`
	TitleSynonyms []string `json:"title_synonyms"`
	Type          string   `json:"type"`
	Source        string   `json:"source"`
	Episodes      int      `json:"episodes"`
	Status        string   `json:"status"`
	Airing        bool     `json:"airing"`
	Aired         Aired    `json:"aired"`
	Duration      string   `json:"duration"`
	Rating        string   `json:"rating"`
	Synopsis      string   `json:"synopsis"`
	Background    string   `json:"background"`
	Year          int      `json:"year"`
	Score         float64  `json:"score"`
	ScoredBy      int      `json:"scored_by"`

	Producers      []Named `json:"producers"`
	Licensors      []Named `json:"licensors"`
	Studios        []Named `json:"studios"`
	Genres         []Named `json:"genres"`
	ExplicitGenres []Named `json:"explicit_genres"`
	Themes         []Named `json:"themes"`
	Demographics   []Named `json:"demographics"`

	Chapters  int     `json:"chapters"`
	Volumes   int     `json:"volumes"`
	Authors   []Named `json:"authors"`
	Published struct {
		String string `json:"string"`
		Prop   struct {
			From struct {
				Year int `json:"year"`
			} `json:"from"`
		} `json:"prop"`
	} `json:"published"`
	Serializations []Named `json:"serializations"`

	Kind string `json:"kind,omitempty"`
}

type AnimeList struct {
	Data []Anime `json:"data"`
}

type AnimeDetail struct {
	Data Anime `json:"data"`
}

type Person struct {
	ID     int    `json:"mal_id"`
	Name   string `json:"name"`
	Images Images `json:"images"`
}

type VoiceActor struct {
	Person   Person `json:"person"`
	Language string `json:"language"`
}

type Character struct {
	Character   Person       `json:"character"`
	Role        string       `json:"role"`
	VoiceActors []VoiceActor `json:"voice_actors"`
}

type StaffMember struct {
	Person    Person   `json:"person"`
	Positions []string `json:"positions"`
}

// Votes regroupe le nombre de votes reçus pour une note de 1 à 10.
type Votes struct {
	Score      int     `json:"score"`
	Votes      int     `json:"votes"`
	Percentage float64 `json:"percentage"`
}

type Reviewer struct {
	Username string `json:"username"`
	Images   Images `json:"images"`
}

type Review struct {
	ID    int      `json:"mal_id"`
	URL   string   `json:"url"`
	Date  string   `json:"date"`
	Score int      `json:"score"`
	Text  string   `json:"review"`
	User  Reviewer `json:"user"`
}

// Community regroupe la répartition des votes et les avis de MyAnimeList.
type Community struct {
	Total   int      `json:"total"`
	Votes   []Votes  `json:"votes"`
	Reviews []Review `json:"reviews"`
}