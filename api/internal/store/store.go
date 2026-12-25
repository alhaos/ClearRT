package store

import (
	"sync"
	"time"

	"github.com/alhaos/ClearRT/internal/rutube"
)

type Store struct {
	mu    sync.Mutex
	items []rutube.Info
}

func New() *Store {
	return &Store{}
}

func (s *Store) Add(item rutube.Info) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].ID == item.ID {
			s.items[i] = item
			return
		}
	}

	s.items = append(s.items, item)
}

func (s *Store) List() []rutube.Info {

	s.mu.Lock()
	defer s.mu.Unlock()

	t := time.Now().Unix()
	kept := s.items[:0]
	for _, item := range s.items {
		if item.Expires > t {
			kept = append(kept, item)
		}
	}
	s.items = kept

	out := make([]rutube.Info, len(s.items))
	copy(out, s.items)
	return out
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true
		}
	}
	return false
}
