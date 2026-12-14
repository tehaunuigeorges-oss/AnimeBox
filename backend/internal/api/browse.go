package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"backend/internal/models"
)


type TypeOption struct {
	Label string
	Value string
}

var animeTypes = []TypeOption{
	{"TV", "tv"},
	{"Movie", "movie"},
	{"OVA", "ova"},
	{"ONA", "ona"},
	{"Special", "special"},
	{"TV Special", "tv_special"},
	{"Music", "music"},
}

var mangaTypes = []TypeOption{
	{"Manga", "manga"},
	{"Manhwa", "manhwa"},
	{"Manhua", "manhua"},
	{"Light Novel", "lightnovel"},
	{"Novel", "novel"},
	{"One-shot", "oneshot"},
	{"Doujinshi", "doujin"},
}


func Types(kind string) []TypeOption {
	if kind == "manga" {
		return mangaTypes
	}
	return animeTypes
}


type BrowseFilters struct {
	GenreID int   
	Type    string 
	Year    int    
	Page    int
	Limit   int 
}

type BrowseResult struct {
	Items      []models.Anime
	TotalPages int
}


func (c *Client) Browse(ctx context.Context, kind string, f BrowseFilters) (BrowseResult, error) {
	v := url.Values{}
	v.Set("sfw", "true")
	v.Set("order_by", "members")
	v.Set("sort", "desc")
	v.Set("page", strconv.Itoa(max(f.Page, 1)))
	v.Set("limit", strconv.Itoa(min(max(f.Limit, 1), 25)))
	if f.GenreID > 0 {
		v.Set("genres", strconv.Itoa(f.GenreID))
	}
	if f.Type != "" {
		v.Set("type", f.Type)
	}
	if f.Year > 0 {

		v.Set("start_date", fmt.Sprintf("%d-01-01", f.Year))
		v.Set("end_date", fmt.Sprintf("%d-12-31", f.Year))
	}

	path := "/anime"
	if kind == "manga" {
		path = "/manga"
	}

	var res struct {
		models.AnimeList
		Pagination struct {
			LastVisiblePage int `json:"last_visible_page"`
		} `json:"pagination"`
	}
	if err := c.get(ctx, path+"?"+v.Encode(), &res); err != nil {
		return BrowseResult{}, err
	}
	if kind == "manga" {
		for i := range res.Data {
			asManga(&res.Data[i])
		}
	}
	return BrowseResult{Items: res.Data, TotalPages: max(res.Pagination.LastVisiblePage, 1)}, nil
}

type cachedGenres struct {
	items   []models.Named
	expires time.Time
}


func (c *Client) Genres(ctx context.Context, kind string) ([]models.Named, error) {
	path := "/genres/anime?filter=genres"
	if kind == "manga" {
		path = "/genres/manga?filter=genres"
	}

	c.mu.Lock()
	entry, ok := c.genres[path]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.items, nil
	}

	var res struct {
		Data []models.Named `json:"data"`
	}
	if err := c.get(ctx, path, &res); err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.genres[path] = cachedGenres{items: res.Data, expires: time.Now().Add(24 * time.Hour)}
	c.mu.Unlock()
	return res.Data, nil
}