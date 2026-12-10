package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"backend/internal/models"
)

var ErrNotFound = errors.New("ressource introuvable")

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) get(ctx context.Context, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("API injoignable : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API %s : code %d", path, resp.StatusCode)
	}

	var body json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return fmt.Errorf("API %s : JSON illisible : %w", path, err)
	}

	var apiErr struct {
		Status int `json:"status"`
	}
	if json.Unmarshal(body, &apiErr) == nil && apiErr.Status >= 400 {
		if apiErr.Status == http.StatusNotFound {
			return ErrNotFound
		}
		return fmt.Errorf("API %s : erreur %d", path, apiErr.Status)
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("API %s : JSON illisible : %w", path, err)
	}
	return nil
}

func (c *Client) list(ctx context.Context, path string, maxPages int) ([]models.Anime, error) {
	var all []models.Anime
	seen := map[int]bool{}
	for page := 1; page <= maxPages; page++ {
		var res struct {
			models.AnimeList
			Pagination struct {
				HasNextPage bool `json:"has_next_page"`
			} `json:"pagination"`
		}
		if err := c.get(ctx, fmt.Sprintf("%s?page=%d", path, page), &res); err != nil {
			return nil, err
		}
		for _, a := range res.Data {
			if !seen[a.ID] {
				seen[a.ID] = true
				all = append(all, a)
			}
		}
		if !res.Pagination.HasNextPage {
			break
		}
	}
	return all, nil
}

func (c *Client) TopAnime(ctx context.Context) ([]models.Anime, error) {
	return c.list(ctx, "/top/anime", 4)
}

func (c *Client) SeasonNow(ctx context.Context) ([]models.Anime, error) {
	return c.list(ctx, "/seasons/now", 5)
}

func (c *Client) Anime(ctx context.Context, id int) (models.Anime, error) {
	var res models.AnimeDetail
	err := c.get(ctx, fmt.Sprintf("/anime/%d", id), &res)
	return res.Data, err
}

// asManga complète les champs que l'API range autrement pour les mangas.
func asManga(m *models.Anime) {
	m.Kind = "manga"
	m.Year = m.Published.Prop.From.Year
}

func (c *Client) TopManga(ctx context.Context) ([]models.Anime, error) {
	mangas, err := c.list(ctx, "/top/manga", 4)
	for i := range mangas {
		asManga(&mangas[i])
	}
	return mangas, err
}

func (c *Client) Manga(ctx context.Context, id int) (models.Anime, error) {
	var res models.AnimeDetail
	err := c.get(ctx, fmt.Sprintf("/manga/%d", id), &res)
	asManga(&res.Data)
	return res.Data, err
}
