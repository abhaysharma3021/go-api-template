package main

import (
	"log"

	"github.com/abhaysharma3021/go-api-template/cmd/app"
	"github.com/abhaysharma3021/go-api-template/cmd/router"
	"github.com/abhaysharma3021/go-api-template/internal/config"
	"github.com/abhaysharma3021/go-api-template/internal/logger"
	"github.com/abhaysharma3021/go-api-template/internal/observability"
)

func main() {
	// Load config
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize logger once for the whole app
	logr, err := logger.NewLogger(cfg)
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}

	// Initialize observability
	obsv := observability.NewObservability(cfg)

	// Create new router
	mux := router.NewRouter(logr)

	// Intialize & Run the app
	myApp := app.NewApp(cfg, logr, obsv, mux)
	myApp.Run()
}
