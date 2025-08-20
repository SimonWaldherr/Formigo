package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"formigo/internal/api"
	"formigo/internal/config"
	"formigo/internal/database"
	"formigo/internal/handlers"
	"formigo/internal/middleware"
	"formigo/internal/templates"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Open database connection
	db, err := database.Open(cfg.DSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate(context.Background(), db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Initialize dependencies
	repo := database.NewRepository(db)
	tmpl := templates.New()
	webHandlers := handlers.New(repo, tmpl)
	apiHandlers := api.New(repo)

	// Setup routes
	mux := http.NewServeMux()

	// Web routes
	mux.HandleFunc("/", webHandlers.ListForms)
	mux.HandleFunc("/form/new", webHandlers.NewForm)
	mux.HandleFunc("/form/save", webHandlers.SaveForm)
	mux.HandleFunc("/form/", webHandlers.AnswerForm)
	mux.HandleFunc("/answer/save", webHandlers.SaveAnswer)
	mux.HandleFunc("/answers/", webHandlers.ListAnswers)

	// API routes (wrapped with CORS)
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/api/forms", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/forms" {
			apiHandlers.ListForms(w, r)
			return
		}
		http.NotFound(w, r)
	})
	apiMux.HandleFunc("/api/forms/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/forms/")
		if strings.HasSuffix(path, "/answers") {
			apiHandlers.GetAnswers(w, r)
			return
		}
		if strings.HasSuffix(path, "/submit") {
			apiHandlers.SubmitAnswer(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.Handle("/api/", middleware.CORS(apiMux))

	// Apply middleware chain
	chain := middleware.Chain(middleware.Recoverer, middleware.Logger, middleware.RequestID, middleware.Security)
	handler := chain(mux)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Println("Shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
