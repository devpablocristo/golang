package usecases

import (
	"context"
	"math"
)

// Repository defines the persistence operations used by Service.
type Repository interface {
	Create(context.Context, Item) error
	List(context.Context) (map[int]Item, error)
	Update(context.Context, Item) error
	Delete(context.Context, int) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateItem(ctx context.Context, item Item) error {
	item, err := prepareItem(item)
	if err != nil {
		return err
	}
	return s.repository.Create(ctx, item)
}

func (s *Service) ListItems(ctx context.Context) (map[int]Item, error) {
	return s.repository.List(ctx)
}

func (s *Service) UpdateItem(ctx context.Context, id int, item Item) error {
	if !validID(id) {
		return ValidationError("invalid item ID")
	}
	item, err := prepareItem(item)
	if err != nil {
		return err
	}
	if item.ID != 0 && item.ID != id {
		return ErrItemIDMismatch
	}
	item.ID = id
	return s.repository.Update(ctx, item)
}

func (s *Service) DeleteItem(ctx context.Context, id int) error {
	if !validID(id) {
		return ValidationError("invalid item ID")
	}
	return s.repository.Delete(ctx, id)
}

func validID(id int) bool {
	return id > 0 && id <= math.MaxInt32
}
