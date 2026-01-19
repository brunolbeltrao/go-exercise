package main

import (
	"log"
	"net/http"
	"time"

	"go-exercise/internal/cache"
	"go-exercise/internal/config"
	httpapi "go-exercise/internal/http"
	"go-exercise/internal/http/handlers"
	"go-exercise/internal/kraken"
	"go-exercise/internal/ltp"
)

func main() {
	cfg := config.FromEnv()

	// Try Redis first, fallback to memory cache
	var c cache.Cache
	redisCache, err := cache.NewRedisCache(
		cfg.RedisHost,
		cfg.RedisPort,
		cfg.RedisPassword,
		cfg.RedisDB,
		cfg.CacheTTL,
	)
	if err != nil {
		log.Printf("Redis connection failed: %v, falling back to memory cache", err)
		c = cache.NewMemoryCache(cfg.CacheTTL)
	} else {
		log.Printf("Using Redis cache at %s:%s", cfg.RedisHost, cfg.RedisPort)
		c = redisCache
	}

	// Wire dependencies
	k := kraken.NewRealClient(cfg.HTTPTimeout)
	svc := ltp.NewService(c, k)
	ltpHandler := handlers.NewLTPHandler(svc)
	router := httpapi.NewRouter(ltpHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
