package inventory_test

import (
	"context"
	"errors"
	"time"

	"monolito/internal/inventory/usecases"
)

type repositoryStub struct {
	item usecases.Item
}

func (r *repositoryStub) Create(_ context.Context, item usecases.Item) error {
	item.ID = 1
	item.CreatedAt = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	item.UpdatedAt = item.CreatedAt
	r.item = item
	return nil
}

func (r *repositoryStub) List(context.Context) (map[int]usecases.Item, error) {
	if r.item.ID == 0 {
		return map[int]usecases.Item{}, nil
	}
	return map[int]usecases.Item{r.item.ID: r.item}, nil
}

func (r *repositoryStub) Update(_ context.Context, item usecases.Item) error {
	if r.item.ID != item.ID {
		return usecases.ErrNotFound
	}
	item.CreatedAt = r.item.CreatedAt
	item.UpdatedAt = item.CreatedAt.Add(time.Second)
	r.item = item
	return nil
}

func (r *repositoryStub) UpdateStock(context.Context, int, int) error {
	return errors.New("unexpected stock update in CRUD tests")
}

func (r *repositoryStub) Delete(_ context.Context, id int) error {
	if r.item.ID != id {
		return usecases.ErrNotFound
	}
	r.item = usecases.Item{}
	return nil
}
