package api

import (
	"backend/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("ressource introuvable")

const cacheTTL = 10 * time.Minute

type cached struct {
	items   []models.Anime
	expires time.Time
}

type Client struct {
	baseURL string
	http    *http.Client

	mu        sync.Mutex
	cache     map[string]cached
	genres    map[string]cachedGenres
	community map[string]communityCached
}

func New(baseURL string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		http:      &http.Client{Timeout: 30 * time.Second},
		cache:     map[string]cached{},
		genres:    map[string]cachedGenres{},
		community: map[string]communityCached{},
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

// list renvoie la liste en cache si elle est encore valide, sinon la télécharge.
func (c *Client) list(ctx context.Context, path string, maxPages int) ([]models.Anime, error) {
	c.mu.Lock()
	entry, ok := c.cache[path]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.items, nil
	}

	items, err := c.fetchList(ctx, path, maxPages)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.cache[path] = cached{items: items, expires: time.Now().Add(cacheTTL)}
	c.mu.Unlock()
	return items, nil
}

func (c *Client) fetchList(ctx context.Context, path string, maxPages int) ([]models.Anime, error) {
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
	shared, err := c.list(ctx, "/top/manga", 4)
	// Copie : la liste en cache est partagée entre les requêtes, on ne la modifie pas.
	mangas := slices.Clone(shared)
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

func (c *Client) SearchAnime(ctx context.Context, query string) ([]models.Anime, error) {
	var res models.AnimeList
	path := "/anime?sfw=true&limit=24&q=" + url.QueryEscape(query)
	err := c.get(ctx, path, &res)
	return res.Data, err
}

func (c *Client) SearchManga(ctx context.Context, query string) ([]models.Anime, error) {
	var res models.AnimeList
	path := "/manga?sfw=true&limit=24&q=" + url.QueryEscape(query)
	err := c.get(ctx, path, &res)
	for i := range res.Data {
		asManga(&res.Data[i])
	}
	return res.Data, err
}

// Characters renvoie les personnages d'un anime (kind "") ou d'un manga (kind "manga").
func (c *Client) Characters(ctx context.Context, kind string, id int) ([]models.Character, error) {
	var res struct {
		Data []models.Character `json:"data"`
	}
	err := c.get(ctx, fmt.Sprintf("/%s/%d/characters", sectionOf(kind), id), &res)
	return res.Data, err
}

func (c *Client) Staff(ctx context.Context, id int) ([]models.StaffMember, error) {
	var res struct {
		Data []models.StaffMember `json:"data"`
	}
	err := c.get(ctx, fmt.Sprintf("/anime/%d/staff", id), &res)
	return res.Data, err
}

const (
	maxReviews    = 5
	maxReviewSize = 700
)

type communityCached struct {
	data    models.Community
	expires time.Time
}

// Community renvoie les votes et les avis de MyAnimeList pour un anime ou un manga.
// kind vaut "manga" pour un manga et "" pour un anime. Le résultat est gardé en cache.
func (c *Client) Community(ctx context.Context, kind string, id int) (models.Community, error) {
	section := "anime"
	if kind == "manga" {
		section = "manga"
	}
	key := fmt.Sprintf("%s/%d", section, id)

	c.mu.Lock()
	entry, ok := c.community[key]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.data, nil
	}

	// Deux appels à la suite : l'API limite le nombre de requêtes par seconde.
	var stats struct {
		Data struct {
			Total  int            `json:"total"`
			Scores []models.Votes `json:"scores"`
		} `json:"data"`
	}
	if err := c.get(ctx, fmt.Sprintf("/%s/%d/statistics", section, id), &stats); err != nil {
		return models.Community{}, err
	}
	var revs struct {
		Data []struct {
			models.Review
			IsSpoiler     bool `json:"is_spoiler"`
			IsPreliminary bool `json:"is_preliminary"`
		} `json:"data"`
	}
	if err := c.get(ctx, fmt.Sprintf("/%s/%d/reviews", section, id), &revs); err != nil {
		return models.Community{}, err
	}

	out := models.Community{Total: stats.Data.Total, Votes: stats.Data.Scores, Reviews: []models.Review{}}
	for _, r := range revs.Data {
		if r.IsSpoiler || r.IsPreliminary {
			continue
		}
		if runes := []rune(r.Text); len(runes) > maxReviewSize {
			r.Text = string(runes[:maxReviewSize]) + "…"
		}
		out.Reviews = append(out.Reviews, r.Review)
		if len(out.Reviews) == maxReviews {
			break
		}
	}

	c.mu.Lock()
	c.community[key] = communityCached{data: out, expires: time.Now().Add(cacheTTL)}
	c.mu.Unlock()
	return out, nil
}

// sectionOf donne le préfixe d'URL de l'API : "manga" pour un manga, "anime" sinon.
func sectionOf(kind string) string {
	if kind == "manga" {
		return "manga"
	}
	return "anime"
}
