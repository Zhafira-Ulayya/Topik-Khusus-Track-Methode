package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-redis-tracker/internal/config"
	pkgredis "github.com/go-redis-tracker/pkg/redis"
	"github.com/go-redis-tracker/routes"
)

func main() {
	// ── Configuration ────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// ── Redis ────────────────────────────────────────────────────
	ctx := context.Background()
	opts := pkgredis.DefaultOptions(cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisDB)
	redisClient, err := pkgredis.NewClient(ctx, opts)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("error closing Redis: %v", err)
		}
	}()
	log.Println("connected to Redis at", cfg.RedisAddr())

	// ── Router ───────────────────────────────────────────────────
	router := routes.Setup(redisClient)

	// ── HTTP Server ──────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── Graceful Shutdown ────────────────────────────────────────
	go func() {
		log.Printf("server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("received signal %s, shutting down…", sig)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server stopped gracefully")
}
