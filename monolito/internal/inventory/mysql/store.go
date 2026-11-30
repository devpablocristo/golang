package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"

	driver "github.com/go-sql-driver/mysql"

	"monolito/internal/inventory/usecases"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, config Config) (*Store, error) {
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
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Create(ctx context.Context, item usecases.Item) error {
	const query = `INSERT INTO items (code, title, description, price, stock, status) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query,
		item.Code, item.Title, item.Description, item.Price, item.Stock, item.Status,
	)
	return err
}

func (s *Store) List(ctx context.Context) (map[int]usecases.Item, error) {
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
		var row itemRow
		err := rows.Scan(
			&row.id, &row.code, &row.title, &row.description, &row.price,
			&row.stock, &row.status, &row.createdAt, &row.updatedAt,
		)
		if err != nil {
			return nil, err
		}
		items[row.id] = row.item()
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) Update(ctx context.Context, item usecases.Item) error {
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

func (s *Store) Delete(ctx context.Context, id int) error {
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
