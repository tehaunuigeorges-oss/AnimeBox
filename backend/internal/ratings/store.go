package ratings

import (
	"backend/internal/models"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Store struct {
	path string
	mu   sync.Mutex
}

func New(path string) *Store {
	return &Store{path: path}
}

func (s *Store) List() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) Get(kind string, id int) (e Entry, ok bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.read()
	if err != nil {
		return Entry{}, false, err
	}
	i := slices.IndexFunc(list, match(kind, id))
	if i < 0 {
		return Entry{}, false, nil
	}
	return list[i], true, nil
}

func (s *Store) Set(item models.Anime, rating float64, review string) (Entry, error) {
	if !Valid(rating, review) {
		return Entry{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.read()
	if err != nil {
		return Entry{}, err
	}
	e := Entry{Item: item, Rating: rating, Review: review, UpdatedAt: time.Now().UTC()}
	if i := slices.IndexFunc(list, match(item.Kind, item.ID)); i >= 0 {
		list[i] = e
	} else {
		list = append(list, e)
	}
	return e, s.write(list)
}

func (s *Store) Remove(kind string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.read()
	if err != nil {
		return err
	}
	return s.write(slices.DeleteFunc(list, match(kind, id)))
}

func match(kind string, id int) func(Entry) bool {
	return func(e Entry) bool { return e.Item.ID == id && e.Item.Kind == kind }
}

func (s *Store) read() ([]Entry, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Entry
	err = json.Unmarshal(data, &list)
	return list, err
}

func (s *Store) write(list []Entry) error {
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
