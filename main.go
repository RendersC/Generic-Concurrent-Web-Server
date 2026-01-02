package main

import (
	"GenericConcurrentWebServer/internal/server"
	"GenericConcurrentWebServer/internal/store"
	"GenericConcurrentWebServer/internal/worker"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	store := store.NewStore[string, string]()
	stats := server.NewStats()

	stopWorker := make(chan struct{})
	go worker.Start(store, stats, stopWorker)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: server.NewRouter(store, stats),
	}

	go func() {
		log.Println("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	close(stopWorker)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Server stopped")
}
