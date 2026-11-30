package main

import (
	"cmp"
	"os"
	"time"

	"monolito/internal/inventory"
)

const (
	mysqlConnectTimeout   = 5 * time.Second
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 15 * time.Second
	httpWriteTimeout      = 15 * time.Second
)

type config struct {
	httpAddress string
	mysql       inventory.MySQLConfig
}

func loadConfig() config {
	return config{
		httpAddress: cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		mysql: inventory.MySQLConfig{
			Host:     cmp.Or(os.Getenv("MYSQL_HOST"), "127.0.0.1"),
			Port:     cmp.Or(os.Getenv("MYSQL_PORT"), "3306"),
			User:     cmp.Or(os.Getenv("MYSQL_USER"), "api_user"),
			Password: os.Getenv("MYSQL_PASSWORD"),
			Database: cmp.Or(os.Getenv("MYSQL_DATABASE"), "inventory"),
		},
	}
}
