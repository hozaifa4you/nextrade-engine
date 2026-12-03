package main

import (
	"nextrade-engine/internal/api/config"
	"nextrade-engine/internal/api/database"
)

func main() {

	cfg := config.Load()
	_, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}

}
