package store

import "sync"

type Store struct {
	mu sync.Mutex
	n  int
}

func (s *Store) AddAll(vs []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range vs {
		s.n += v
	}
}

func (s *Store) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}
