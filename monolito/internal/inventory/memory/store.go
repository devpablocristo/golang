package memory

import (
	"context"
	"maps"
	"sync"
	"time"

	"monolito/internal/inventory/usecases"
)

type Store struct {
	mu     sync.RWMutex
	items  map[int]usecases.Item
	lastID int
}

func New() *Store {
	return &Store{items: make(map[int]usecases.Item)}
}

func (s *Store) Create(ctx context.Context, item usecases.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	s.lastID++
	now := time.Now().UTC()
	item.ID = s.lastID
	item.CreatedAt = now
	item.UpdatedAt = now
	s.items[item.ID] = item
	return nil
}

func (s *Store) List(ctx context.Context) (map[int]usecases.Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return maps.Clone(s.items), nil
}

func (s *Store) Update(ctx context.Context, item usecases.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	current, exists := s.items[item.ID]
	if !exists {
		return usecases.ErrNotFound
	}
	item.CreatedAt = current.CreatedAt
	item.UpdatedAt = time.Now().UTC()
	s.items[item.ID] = item
	return nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.items[id]; !exists {
		return usecases.ErrNotFound
	}
	delete(s.items, id)
	return nil
}
