package main

import (
	"log"
	"net/http"
	"nextrade-engine/internal/api/auth"
	"nextrade-engine/internal/api/config"
	"nextrade-engine/internal/api/database"
	"nextrade-engine/internal/api/handler"
	"nextrade-engine/internal/api/repository"
	"nextrade-engine/internal/api/router"
	"nextrade-engine/internal/api/services"
	"time"
)

func main() {
	cfg := config.Load()
	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTLMinutes)
	userRepo := repository.NewUserRepository(db)

	authService, err := services.NewAuthService(userRepo, tokens)
	if err != nil {
		panic(err)
	}

	authHandler := handler.NewAuthHandler(authService, tokens.TTL())
	r := router.New(authHandler, tokens)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server running on http://localhost:%s", cfg.Port)
	log.Fatal(server.ListenAndServe())
}
