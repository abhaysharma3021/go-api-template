package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/abhaysharma3021/go-api-template/internal/config"
	"github.com/abhaysharma3021/go-api-template/internal/logger"
	"github.com/abhaysharma3021/go-api-template/internal/observability"
)

type App struct {
	cfg           *config.Config
	logger        *logger.Logger
	observability *observability.Observability

	httpServer *http.Server
	mainMux    *http.ServeMux

	wg sync.WaitGroup
}

func NewApp(cfg *config.Config,
	log *logger.Logger,
	obsv *observability.Observability,
	mux *http.ServeMux) *App {

	mainMux := mux

	return &App{
		cfg:           cfg,
		logger:        log,
		observability: obsv,
		mainMux:       mainMux,
	}
}

// StartHTTPServer starts the HTTP server in a goroutine for graceful handling
func (a *App) StartHTTPServer() error {
	addr := ":" + a.cfg.App.Port
	a.httpServer = &http.Server{
		Addr:         addr,
		Handler:      a.mainMux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	a.logger.Info("Starting HTTP server", "address", addr)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Error("HTTP server error", "error", err)
		}
	}()

	return nil
}

func (a *App) Shutdown(ctx context.Context) {
	a.logger.Info("Shutting down HTTP server")
	if a.httpServer != nil {
		if err := a.httpServer.Shutdown(ctx); err != nil {
			a.logger.Error("HTTP server shutdown error", "error", err)
		}
	}
	a.wg.Wait() // wait for HTTP server goroutine(s) to finish

	// Shutdown observability components
	a.observability.Shutdown(ctx)

	// Close logger resources
	a.logger.Close()

	a.logger.Info("Shutdown complete")
}

func (a *App) Run() {
	a.logger.Info("Application started", "env", a.cfg.App.Env)

	// Starts metrics server
	a.observability.StartMetricsServer()

	// Initialize tracing
	ctx := context.Background()
	err := a.observability.InitTracing(ctx)
	if err != nil {
		a.logger.Error("Failed to initialize tracing", "error", err)
	}

	// Start HTTP Server
	if err := a.StartHTTPServer(); err != nil {
		a.logger.Error("Failed to start HTTP server", "error", err)
		return
	}

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop // wait until SIGINT/SIGTERM
	a.logger.Info("Shutting down gracefully..")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	a.Shutdown(shutdownCtx)
}
