package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"monolito/internal/inventory/usecases"
	"monolito/internal/inventory/httpapi"
	"monolito/internal/inventory/memory"
	"monolito/internal/inventory/mysql"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var repository usecases.Repository = memory.New()
	backend := "memory"
	if host := os.Getenv("MYSQL_HOST"); host != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		store, err := mysql.Open(ctx, mysql.Config{
			Host:     host,
			Port:     cmp.Or(os.Getenv("MYSQL_PORT"), "3306"),
			User:     cmp.Or(os.Getenv("MYSQL_USER"), "api_user"),
			Password: os.Getenv("MYSQL_PASSWORD"),
			Database: cmp.Or(os.Getenv("MYSQL_DATABASE"), "inventory"),
		})
		cancel()
		if err != nil {
			return fmt.Errorf("open MySQL: %w", err)
		}
		defer func() {
			if err := store.Close(); err != nil {
				log.Printf("close MySQL: %v", err)
			}
		}()
		repository = store
		backend = "MySQL"
	}

	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		Handler:           httpapi.NewHandler(usecases.New(repository)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	log.Printf("Inventory API listening on %s (%s storage)", server.Addr, backend)
	return server.ListenAndServe()
}
