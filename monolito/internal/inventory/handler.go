package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	dto "monolito/internal/inventory/handler"
	"monolito/internal/inventory/usecases"
)

type itemUseCases interface {
	CreateItem(context.Context, usecases.Item) error
	ListItems(context.Context) (map[int]usecases.Item, error)
	SummarizeLowStock(context.Context) (usecases.LowStockSummary, error)
	UpdateItem(context.Context, int, usecases.Item) error
	UpdateStock(context.Context, int, int) error
	DeleteItem(context.Context, int) error
}

type Handler struct {
	useCases itemUseCases
	mux      *http.ServeMux
}

func NewHandler(useCases itemUseCases) *Handler {
	h := &Handler{useCases: useCases, mux: http.NewServeMux()}
	h.mux.HandleFunc("GET /items", h.list)
	h.mux.HandleFunc("GET /items/low-stock", h.summarizeLowStock)
	h.mux.HandleFunc("POST /items", h.create)
	h.mux.HandleFunc("PUT /items/{id}", h.updateItem)
	h.mux.HandleFunc("PATCH /items/{id}/stock", h.updateStock)
	h.mux.HandleFunc("DELETE /items/{id}", h.delete)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.useCases.ListItems(r.Context())
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	response := make(map[int]dto.ItemResponse, len(items))
	for id, item := range items {
		response[id] = dto.NewItemResponse(item)
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) summarizeLowStock(w http.ResponseWriter, r *http.Request) {
	summary, err := h.useCases.SummarizeLowStock(r.Context())
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.LowStockSummaryResponse{
		ItemCount:  summary.ItemCount,
		TotalUnits: summary.TotalUnits,
	})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	request, ok := readItemRequest(w, r)
	if !ok {
		return
	}
	if err := h.useCases.CreateItem(r.Context(), request.Item()); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, "item saved successfully")
}

func (h *Handler) updateItem(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	request, ok := readItemRequest(w, r)
	if !ok {
		return
	}
	if err := h.useCases.UpdateItem(r.Context(), id, request.Item()); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, "item updated successfully")
}

func (h *Handler) updateStock(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	var request dto.StockRequest
	if !readJSON(w, r, &request) {
		return
	}
	if err := h.useCases.UpdateStock(r.Context(), id, request.Stock); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.StockResponse{ID: id, Stock: request.Stock})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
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

func readItemRequest(w http.ResponseWriter, r *http.Request) (dto.ItemRequest, bool) {
	var request dto.ItemRequest
	if !readJSON(w, r, &request) {
		return dto.ItemRequest{}, false
	}
	return request, true
}

func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid item JSON")
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "expected one JSON object")
		return false
	}
	return true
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
