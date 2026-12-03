
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request started")

		time.Sleep(5 * time.Second)

		w.Write([]byte("Work completed"))
		log.Println("Request completed")
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Start HTTP server.
	go func() {
		log.Println("Server listening on :8080")

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	// Wait for SIGINT or SIGTERM.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop

	log.Println("Shutdown signal received")

	// Allow existing requests to complete.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Println("Graceful shutdown failed:", err)

		// Forcefully close remaining connections.
		if err := server.Close(); err != nil {
			log.Println("Force close failed:", err)
		}
	}

	log.Println("HTTP server stopped")
}
