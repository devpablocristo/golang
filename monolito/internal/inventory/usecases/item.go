package usecases

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

type Item struct {
	ID          int
	Code        string
	Title       string
	Description string
	Price       float64
	Stock       int
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type LowStockSummary struct {
	ItemCount  int
	TotalUnits int64
}

// PrepareItem validates the writable item fields and rounds its price.
func PrepareItem(item Item) (Item, error) {
	if strings.TrimSpace(item.Code) == "" || strings.TrimSpace(item.Title) == "" {
		return Item{}, ValidationError("code and title are required")
	}
	if utf8.RuneCountInString(item.Code) > 255 || utf8.RuneCountInString(item.Title) > 255 ||
		utf8.RuneCountInString(item.Status) > 50 || len(item.Description) > 65535 {
		return Item{}, ValidationError("item text is too long")
	}
	if math.IsNaN(item.Price) || math.Abs(item.Price) > 99999999.99 ||
		item.Stock < math.MinInt32 || item.Stock > math.MaxInt32 {
		return Item{}, ValidationError("price or stock is out of range")
	}

	item.Price = math.Round(item.Price*100) / 100
	return item, nil
}
