package inventory_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monolito/internal/inventory"
)

func TestInventoryLifecycle(t *testing.T) {
	router := inventory.NewHandler(inventory.NewUseCases(&repositoryStub{}))

	steps := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{"empty inventory", http.MethodGet, "/items", "", http.StatusOK},
		{"create without server fields", http.MethodPost, "/items", `{"code":"A","title":"Original"}`, http.StatusOK},
		{"invalid JSON", http.MethodPut, "/items/1", `{`, http.StatusBadRequest},
		{"invalid URL ID", http.MethodPut, "/items/0", `{"code":"A","title":"Updated"}`, http.StatusBadRequest},
		{"conflicting body ID", http.MethodPut, "/items/1", `{"id":2,"code":"A","title":"Updated"}`, http.StatusBadRequest},
		{"update with URL ID", http.MethodPut, "/items/1", `{"code":"A","title":"Updated"}`, http.StatusOK},
		{"repeat unchanged update", http.MethodPut, "/items/1", `{"code":"A","title":"Updated"}`, http.StatusOK},
		{"update missing item", http.MethodPut, "/items/2", `{"code":"A","title":"Updated"}`, http.StatusNotFound},
		{"read updated item", http.MethodGet, "/items", "", http.StatusOK},
		{"delete item", http.MethodDelete, "/items/1", "", http.StatusOK},
		{"delete missing item", http.MethodDelete, "/items/1", "", http.StatusNotFound},
	}
	for _, step := range steps {
		request := httptest.NewRequest(step.method, step.path, strings.NewReader(step.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != step.status {
			t.Errorf("%s: status = %d, want %d (%s)", step.name, response.Code, step.status, response.Body)
			continue
		}
		if step.method != http.MethodGet {
			continue
		}
		var items map[int]struct {
			Title     string    `json:"title"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &items); err != nil || items == nil {
			t.Fatalf("%s: invalid inventory response %s (%v)", step.name, response.Body, err)
		}
		if step.name == "empty inventory" && len(items) != 0 {
			t.Errorf("expected an empty inventory, got %v", items)
		}
		if step.name == "read updated item" {
			updated := items[1]
			if updated.Title != "Updated" || updated.CreatedAt.IsZero() || updated.UpdatedAt.Before(updated.CreatedAt) {
				t.Errorf("unexpected updated item: %+v", updated)
			}
		}
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	router := inventory.NewHandler(inventory.NewUseCases(&repositoryStub{}))
	cases := []struct {
		name string
		body string
	}{
		{name: "missing code", body: `{"title":"Example"}`},
		{name: "blank title", body: `{"code":"A","title":" "}`},
		{name: "multiple objects", body: `{"code":"A","title":"Example"} {}`},
		{name: "invalid timestamp", body: `{"code":"A","title":"Example","created_at":"invalid"}`},
		{name: "price exceeds schema range", body: `{"code":"A","title":"Example","price":100000000}`},
		{name: "stock exceeds schema range", body: `{"code":"A","title":"Example","stock":2147483648}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(tc.body))
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d (%s)", res.Code, http.StatusBadRequest, res.Body)
			}
		})
	}
}
