package main

import (
	"log"
	"proxy/internal/proxy"
	"proxy/pkg/config"
)

func main() {
	cfg := config.NewConfig()

	server := proxy.NewServer(cfg.Address())

	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
