package mysql

import (
	"database/sql"

	"monolito/internal/inventory/usecases"
)

type ItemRow struct {
	ID          int
	Code        string
	Title       string
	Description string
	Price       float64
	Stock       int
	Status      string
	CreatedAt   sql.NullTime
	UpdatedAt   sql.NullTime
}

func (row ItemRow) Item() usecases.Item {
	return usecases.Item{
		ID:          row.ID,
		Code:        row.Code,
		Title:       row.Title,
		Description: row.Description,
		Price:       row.Price,
		Stock:       row.Stock,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}
