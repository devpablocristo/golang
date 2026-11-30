package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"monolito/internal/inventory/usecases"
)

type itemUseCases interface {
	CreateItem(context.Context, usecases.Item) error
	ListItems(context.Context) (map[int]usecases.Item, error)
	UpdateItem(context.Context, int, usecases.Item) error
	DeleteItem(context.Context, int) error
}

type handler struct {
	useCases itemUseCases
}

type itemJSON struct {
	ID          int       `json:"id"`
	Code        string    `json:"code"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewHandler(useCases itemUseCases) http.Handler {
	h := handler{useCases: useCases}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", h.list)
	mux.HandleFunc("POST /items", h.create)
	mux.HandleFunc("PUT /items/{id}", h.update)
	mux.HandleFunc("DELETE /items/{id}", h.delete)
	return mux
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.useCases.ListItems(r.Context())
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	response := make(map[int]itemJSON, len(items))
	for id, item := range items {
		response[id] = itemJSON(item)
	}
	writeJSON(w, http.StatusOK, response)
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	item, ok := readItem(w, r)
	if !ok {
		return
	}
	if err := h.useCases.CreateItem(r.Context(), item); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, "item saved successfully")
}

func (h handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	item, ok := readItem(w, r)
	if !ok {
		return
	}
	if err := h.useCases.UpdateItem(r.Context(), id, item); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, "item updated successfully")
}

func (h handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	if err := h.useCases.DeleteItem(r.Context(), id); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, "item deleted successfully")
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid item ID")
		return 0, false
	}
	return int(id), true
}

func readItem(w http.ResponseWriter, r *http.Request) (usecases.Item, bool) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	var item itemJSON
	if err := decoder.Decode(&item); err != nil {
		writeError(w, http.StatusBadRequest, "invalid item JSON")
		return usecases.Item{}, false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "expected one JSON object")
		return usecases.Item{}, false
	}
	return usecases.Item(item), true
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	var validation usecases.ValidationError
	switch {
	case errors.Is(err, usecases.ErrItemIDMismatch):
		writeError(w, http.StatusBadRequest, "body ID must match URL ID")
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, validation.Error())
	case errors.Is(err, usecases.ErrNotFound):
		writeError(w, http.StatusNotFound, "item not found")
	default:
		log.Printf("inventory request failed: %v", err)
		writeError(w, http.StatusInternalServerError, "inventory operation failed")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
