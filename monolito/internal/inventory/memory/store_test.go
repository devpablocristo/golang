package memory

import (
	"context"
	"sync"
	"testing"

	"monolito/internal/inventory/usecases"
)

func TestMemoryStoreConcurrentWritesAndSnapshot(t *testing.T) {
	const count = 16
	ctx := context.Background()
	repo := New()

	var writers sync.WaitGroup
	for range count {
		writers.Add(1)
		go func() {
			defer writers.Done()
			if err := repo.Create(ctx, usecases.Item{Title: "Inventory item"}); err != nil {
				t.Error(err)
			}
			if _, err := repo.List(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	writers.Wait()

	snapshot, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot) != count {
		t.Fatalf("snapshot has %d items, want %d", len(snapshot), count)
	}
	delete(snapshot, 1)

	current, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(current) != count {
		t.Errorf("snapshot mutation changed the repository: it now has %d items, want %d", len(current), count)
	}
}
