package mysql

import (
	"database/sql"

	"monolito/internal/inventory/usecases"
)

type itemRow struct {
	id          int
	code        string
	title       string
	description string
	price       float64
	stock       int
	status      string
	createdAt   sql.NullTime
	updatedAt   sql.NullTime
}

func (row itemRow) item() usecases.Item {
	return usecases.Item{
		ID:          row.id,
		Code:        row.code,
		Title:       row.title,
		Description: row.description,
		Price:       row.price,
		Stock:       row.stock,
		Status:      row.status,
		CreatedAt:   row.createdAt.Time,
		UpdatedAt:   row.updatedAt.Time,
	}
}
