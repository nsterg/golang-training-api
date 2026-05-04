package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"training-api/internal/handler"
	"training-api/internal/middleware"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Register background services here, passing the shared context.
	// Remove the line below once real services are added.
	_ = ctx
	// Example:
	// wg.Add(1)
	// go func() {
	// 	defer wg.Done()
	// 	runWorker(ctx)
	// }()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /users", handler.ListUsers)
	mux.HandleFunc("POST /users", handler.CreateUser)
	mux.HandleFunc("GET /users/enriched", handler.EnrichUsers)

	srv := &http.Server{Addr: ":8080", Handler: middleware.Chain(mux, middleware.Trace, middleware.Trace2)}

	go func() {
		log.Println("starting server on :8080")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown signal received")

	// 1. Cancel context — signals all background services to stop.
	cancel()

	// 2. Wait for all background services to finish.
	wg.Wait()
	log.Println("all services stopped")

	// 3. Shut down the HTTP server gracefully.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("server shutdown:", err)
	}
	log.Println("server stopped")
}
