package inventory_test

import (
	"context"
	"errors"
	"testing"

	"monolito/internal/inventory"
	"monolito/internal/inventory/usecases"
)

func TestCreateItemAppliesInventoryRules(t *testing.T) {
	ctx := context.Background()
	useCases := inventory.NewUseCases(&repositoryStub{})

	var invalid usecases.ValidationError
	if err := useCases.CreateItem(ctx, usecases.Item{Title: "Cuaderno"}); !errors.As(err, &invalid) {
		t.Fatalf("create without code: got %v, want a validation error", err)
	}
	if err := useCases.CreateItem(ctx, usecases.Item{
		Code: "A", Title: "Cuaderno", Price: 9.999,
	}); err != nil {
		t.Fatal(err)
	}

	items, err := useCases.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[1].Price != 10 {
		t.Fatalf("expected one item with a normalized price of 10, got %+v", items)
	}
}

func TestUpdateItemRejectsConflictingID(t *testing.T) {
	ctx := context.Background()
	useCases := inventory.NewUseCases(&repositoryStub{})
	if err := useCases.CreateItem(ctx, usecases.Item{Code: "A", Title: "Original"}); err != nil {
		t.Fatal(err)
	}

	err := useCases.UpdateItem(ctx, 1, usecases.Item{ID: 2, Code: "A", Title: "Changed"})
	if !errors.Is(err, usecases.ErrItemIDMismatch) {
		t.Fatalf("update with conflicting ID: got %v, want %v", err, usecases.ErrItemIDMismatch)
	}
	items, err := useCases.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[1].Title != "Original" {
		t.Fatalf("expected the original item to remain, got %+v", items)
	}
}
