package models

type Format struct {
	Image_url       string `json:"image_url"`
	Small_image_url string `json:"small_image_url"`
	Large_image_url string `json:"large_image_url"`
}

type Images struct {
	Jpg  Format `json:"jpg"`
	Webp Format `json:"webp"`
}

type Trailer struct {
}

type Titles struct {
}

type Synonyms struct {
}

type Aired struct {
}

type Producers struct {
}

type Licensors struct {
}

type Studios struct {
}

type Genres struct {
}

type Themes struct {
}

type Demographics struct {
}

type Explicit_genres struct {
}

type Anime struct {
	Mal_id          int             `json:"mal_id"`
	Url             string          `json:"url"`
	Images          Images          `json:"images"`
	Trailer         Trailer         `json:"trailer"`
	Approved        bool            `json:"approved"`
	Titles          Titles          `json:"titles"`
	Title           string          `json:"title"`
	Title_english   string          `json:"title_english"`
	Title_japanese  string          `json:"title_japanese"`
	Title_synonyms  Synonyms        `json:"title_synonyms"`
	Type            string          `json:"type"`
	Source          string          `json:"source"`
	Episodes        int             `json:"episodes"`
	Status          string          `json:"status"`
	Airing          bool            `json:"airing"`
	Aired           Aired           `json:"aired"`
	Duration        string          `json:"duration"`
	Rating          string          `json:"rating"`
	Synopsis        string          `json:"synopsis"`
	Background      string          `json:"background"`
	Season          string          `json:"season"`
	Year            int             `json:"year"`
	Producers       Producers       `json:"producers"`
	Licensors       Licensors       `json:"licensors"`
	Studios         Studios         `json:"studios"`
	Genres          Genres          `json:"genres"`
	Explicit_genres Explicit_genres `json:"Explicit_genres"`
	Themes          Themes          `json:"themes"`
	Demographics    Demographics    `json:"demographics"`
}
