package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tripura-gpf-backend/config"
	"tripura-gpf-backend/internal/database"
	transport "tripura-gpf-backend/internal/transport/http"
)

func main() {
	log.Println("Starting secure runtime bootstrap sequence for O/o Accountant General Tripura mGPF app...")

	cfg := config.LoadConfig()

	pool, err := database.NewConnectionPool(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("Critical system initialization failure: %v\n", err)
	}
	defer pool.Close()

	routerEngine := transport.NewRouterEngine(pool)
	router := routerEngine.SetupRoutes()

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("mGPF production backend gateway listening stably on port %s\n", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Unexpected gateway runtime drop: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Termination interrupt signature processed. Closing engine boundaries gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown un-gracefully: %v\n", err)
	}

	log.Println("mGPF core environment instances closed down clean.")
}
