// Package store persists todo items in a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	path  string
	Items []Item `json:"items"`
}

var ErrNotFound = errors.New("item not found")

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, s)
}

func (s *Store) Add(title string) Item {
	id := 1
	if n := len(s.Items); n > 0 {
		id = s.Items[n-1].ID + 1
	}
	it := Item{ID: id, Title: title, CreatedAt: time.Now()}
	s.Items = append(s.Items, it)
	return it
}

func (s *Store) Complete(id int) error {
	for i := range s.Items {
		if s.Items[i].ID == id {
			s.Items[i].Done = true
			return nil
		}
	}
	return ErrNotFound
}

func (s *Store) Save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}
