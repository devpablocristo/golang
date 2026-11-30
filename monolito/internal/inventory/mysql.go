package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"

	driver "github.com/go-sql-driver/mysql"

	"monolito/internal/inventory/mysql"
	"monolito/internal/inventory/usecases"
)

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type MySQLRepository struct {
	db *sql.DB
}

func OpenMySQLRepository(ctx context.Context, config MySQLConfig) (*MySQLRepository, error) {
	if config.Password == "" {
		return nil, errors.New("MYSQL_PASSWORD must be set")
	}

	cfg := driver.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(config.Host, config.Port)
	cfg.User = config.User
	cfg.Passwd = config.Password
	cfg.DBName = config.Database
	cfg.ParseTime = true
	// Count matching rows even when an UPDATE leaves the values unchanged.
	cfg.ClientFoundRows = true
	cfg.Params = map[string]string{"charset": "utf8mb4", "time_zone": "'+00:00'"}

	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("configure connection: %w", err)
	}
	db := sql.OpenDB(connector)
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", errors.Join(err, db.Close()))
	}
	return &MySQLRepository{db: db}, nil
}

func (s *MySQLRepository) Close() error {
	return s.db.Close()
}

func (s *MySQLRepository) Create(ctx context.Context, item usecases.Item) error {
	const query = `INSERT INTO items (code, title, description, price, stock, status) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query,
		item.Code, item.Title, item.Description, item.Price, item.Stock, item.Status,
	)
	return err
}

func (s *MySQLRepository) List(ctx context.Context) (map[int]usecases.Item, error) {
	const query = `
		SELECT id, code, title, COALESCE(description, ''), COALESCE(price, 0),
		       COALESCE(stock, 0), COALESCE(status, ''), created_at, updated_at
		FROM items`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make(map[int]usecases.Item)
	for rows.Next() {
		var row mysql.ItemRow
		err := rows.Scan(
			&row.ID, &row.Code, &row.Title, &row.Description, &row.Price,
			&row.Stock, &row.Status, &row.CreatedAt, &row.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		items[row.ID] = row.Item()
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *MySQLRepository) Update(ctx context.Context, item usecases.Item) error {
	const query = `
		UPDATE items SET code=?, title=?, description=?, price=?, stock=?, status=?, updated_at=CURRENT_TIMESTAMP
		WHERE id=?`
	result, err := s.db.ExecContext(ctx, query,
		item.Code, item.Title, item.Description, item.Price, item.Stock, item.Status, item.ID,
	)
	if err != nil {
		return err
	}
	return requireMatchingItem(result)
}

func (s *MySQLRepository) UpdateStock(ctx context.Context, id, stock int) error {
	const query = `UPDATE items SET stock=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := s.db.ExecContext(ctx, query, stock, id)
	return err
}

func (s *MySQLRepository) Delete(ctx context.Context, id int) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM items WHERE id=?`, id)
	if err != nil {
		return err
	}
	return requireMatchingItem(result)
}

func requireMatchingItem(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return usecases.ErrNotFound
	}
	return nil
}
