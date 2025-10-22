package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sensitive-data-flagger/internal/handlers"
)

func main() {
	port := getPort()
	server := createServer(port)

	startServer(server, port)
	waitForShutdown(server)
}

// getPort retrieves the port from environment variable or returns default
func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	return port
}

// setupRoutes configures all HTTP routes
func setupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/flagdata", handlers.FlagDataHandler)
	return mux
}

// createServer initializes the HTTP server with configured routes and timeouts
func createServer(port string) *http.Server {
	return &http.Server{
		Addr:         ":" + port,
		Handler:      setupRoutes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// startServer starts the HTTP server in a goroutine
func startServer(server *http.Server, port string) {
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()
}

// waitForShutdown waits for interrupt signal and performs graceful shutdown
func waitForShutdown(server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
