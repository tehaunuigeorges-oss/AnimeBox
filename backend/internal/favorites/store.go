package favorites

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"backend/internal/models"
)

type Store struct {
	path string
	mu   sync.Mutex 
}

func New(path string) *Store {
	return &Store{path: path}
}

func (s *Store) List() ([]models.Anime, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) Add(anime models.Anime) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.read()
	if err != nil {
		return err
	}
	if slices.ContainsFunc(list, func(a models.Anime) bool { return a.ID == anime.ID && a.Kind == anime.Kind }) {
		return nil
	}
	return s.write(append(list, anime))
}

// Remove retire un favori. Un anime et un manga peuvent avoir le même identifiant.
func (s *Store) Remove(kind string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.read()
	if err != nil {
		return err
	}
	return s.write(slices.DeleteFunc(list, func(a models.Anime) bool { return a.ID == id && a.Kind == kind }))
}

func (s *Store) read() ([]models.Anime, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil 
	}
	if err != nil {
		return nil, err
	}
	var list []models.Anime
	err = json.Unmarshal(data, &list)
	return list, err
}

func (s *Store) write(list []models.Anime) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}