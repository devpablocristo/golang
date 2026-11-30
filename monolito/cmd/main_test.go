package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInventoryRoutes(t *testing.T) {
	handler := http.NewServeMux()
	handler.HandleFunc("GET /items", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	router := inventoryRoutes(handler)

	tests := []struct {
		path   string
		status int
	}{
		{path: "/items", status: http.StatusOK},
		{path: "/mysql/items", status: http.StatusOK},
		{path: "/memory/items", status: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d", response.Code, tc.status)
			}
		})
	}
}
