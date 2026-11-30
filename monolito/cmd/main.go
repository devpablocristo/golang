package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"monolito/internal/inventory"
)

func main() {
	if err := run(loadConfig()); err != nil {
		log.Fatal(err)
	}
}

func run(cfg config) error {
	ctx, cancel := context.WithTimeout(context.Background(), mysqlConnectTimeout)
	repository, err := inventory.OpenMySQLRepository(ctx, cfg.mysql)
	cancel()
	if err != nil {
		return fmt.Errorf("open MySQL: %w", err)
	}
	defer func() {
		if err := repository.Close(); err != nil {
			log.Printf("close MySQL: %v", err)
		}
	}()

	handler := inventory.NewHandler(inventory.NewUseCases(repository))
	return serveHTTP(cfg.httpAddress, inventoryRoutes(handler))
}

func inventoryRoutes(handler http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/mysql/", http.StripPrefix("/mysql", handler))
	mux.Handle("/", handler)
	return mux
}

func serveHTTP(address string, handler http.Handler) error {
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
	}
	log.Printf("Inventory API listening on %s", server.Addr)
	return server.ListenAndServe()
}
