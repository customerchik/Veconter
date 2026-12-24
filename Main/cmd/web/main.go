package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"veconter/main/internal/db"
	"veconter/main/internal/handlers"
	"veconter/main/internal/services"
)

func main() {
	var (
		addr         string
		templatesDir string
	)

	flag.StringVar(&addr, "addr", ":443", "Address for HTTP server")
	flag.StringVar(&templatesDir, "templates", "templates", "Path to HTML templates directory")
	flag.Parse()

	// Инициализация подключения к БД.
	dbConfig := db.LoadConfig()
	database, err := db.NewPostgresDB(dbConfig)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	newsService := services.NewNewsService(repo)
	handler, err := handlers.NewHandler(templatesDir, newsService)
	if err != nil {
		log.Fatalf("failed to initialize handlers: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Veconter web service started on http://localhost%s", addr)
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	case <-shutdown:
		log.Println("shutting down server")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
			if closeErr := server.Close(); closeErr != nil {
				log.Printf("server close failed: %v", closeErr)
			}
		}
	}
}
