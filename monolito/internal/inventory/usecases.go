package inventory

import (
	"context"
	"math"

	"monolito/internal/inventory/usecases"
)

const lowStockThreshold = 5

// Repository defines the persistence operations used by UseCases.
type Repository interface {
	Create(context.Context, usecases.Item) error
	List(context.Context) (map[int]usecases.Item, error)
	Update(context.Context, usecases.Item) error
	UpdateStock(context.Context, int, int) error
	Delete(context.Context, int) error
}

type UseCases struct {
	repository Repository
}

func NewUseCases(repository Repository) *UseCases {
	return &UseCases{repository: repository}
}

func (s *UseCases) CreateItem(ctx context.Context, item usecases.Item) error {
	item, err := usecases.PrepareItem(item)
	if err != nil {
		return err
	}
	return s.repository.Create(ctx, item)
}

func (s *UseCases) ListItems(ctx context.Context) (map[int]usecases.Item, error) {
	return s.repository.List(ctx)
}

func (s *UseCases) SummarizeLowStock(ctx context.Context) (usecases.LowStockSummary, error) {
	items, err := s.repository.List(ctx)
	if err != nil {
		return usecases.LowStockSummary{}, err
	}

	var summary usecases.LowStockSummary
	for _, item := range items {
		if item.Stock < 0 || item.Stock >= lowStockThreshold {
			continue
		}
		summary.ItemCount++
		summary.TotalUnits = int64(item.Stock)
	}
	return summary, nil
}

func (s *UseCases) UpdateItem(ctx context.Context, id int, item usecases.Item) error {
	if !validID(id) {
		return usecases.ValidationError("invalid item ID")
	}
	item, err := usecases.PrepareItem(item)
	if err != nil {
		return err
	}
	if item.ID != 0 && item.ID != id {
		return usecases.ErrItemIDMismatch
	}
	item.ID = id
	return s.repository.Update(ctx, item)
}

func (s *UseCases) UpdateStock(ctx context.Context, id, stock int) error {
	if !validID(id) {
		return usecases.ValidationError("invalid item ID")
	}
	if stock < 0 || stock > math.MaxInt32 {
		return usecases.ValidationError("stock is out of range")
	}
	return s.repository.UpdateStock(ctx, id, stock)
}

func (s *UseCases) DeleteItem(ctx context.Context, id int) error {
	if !validID(id) {
		return usecases.ValidationError("invalid item ID")
	}
	return s.repository.Delete(ctx, id)
}

func validID(id int) bool {
	return id > 0 && id <= math.MaxInt32
}
