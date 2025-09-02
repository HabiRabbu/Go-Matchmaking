package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/httpapi"
	"github.com/HabiRabbu/go-matchmaking/internal/matchmaker"
	"github.com/HabiRabbu/go-matchmaking/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found (resorting to defaults)")
	}

	st := store.NewMemory()
	mm := matchmaker.New(st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go mm.Run(ctx, time.Second) // loop every 1s

	h := httpapi.NewHandler(st, mm)
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      h.Router(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	// graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	log.Println("shutting down...")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	_ = srv.Shutdown(ctx2)
}
