package store

import "sync"

type Store struct {
	mu sync.Mutex
	n  int
}

func (s *Store) AddAll(vs []int) {
	for _, v := range vs {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.n += v
	}
}

func (s *Store) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}
