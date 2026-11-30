package handler

import (
	"time"

	"monolito/internal/inventory/usecases"
)

type LowStockSummaryResponse struct {
	ItemCount  int   `json:"item_count"`
	TotalUnits int64 `json:"total_units"`
}

type StockRequest struct {
	Stock int `json:"stock"`
}

type StockResponse struct {
	ID    int `json:"id"`
	Stock int `json:"stock"`
}

type ItemRequest struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Status      string  `json:"status"`

	// Existing clients can send dates. Persistence assigns the stored timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (request ItemRequest) Item() usecases.Item {
	return usecases.Item{
		ID:          request.ID,
		Code:        request.Code,
		Title:       request.Title,
		Description: request.Description,
		Price:       request.Price,
		Stock:       request.Stock,
		Status:      request.Status,
	}
}

type ItemResponse struct {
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

func NewItemResponse(item usecases.Item) ItemResponse {
	return ItemResponse{
		ID:          item.ID,
		Code:        item.Code,
		Title:       item.Title,
		Description: item.Description,
		Price:       item.Price,
		Stock:       item.Stock,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
