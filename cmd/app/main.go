// Package main is the entry point for the usdt-rate application.
package main

import (
	"fmt"
	"os"
	"usdt-rate/internal/app"
	"usdt-rate/internal/config"
	"usdt-rate/internal/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = log.Sync() }()

	app.Run(cfg, log)
}
