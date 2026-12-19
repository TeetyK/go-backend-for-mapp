package main

import (
	"log"

	"go-backend-for-mapp/internal/config"
	"go-backend-for-mapp/internal/interfaces/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	router := http.SetupRouter(cfg)

	addr := ":" + cfg.ServerPort
	log.Printf("Go banking microservice starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
