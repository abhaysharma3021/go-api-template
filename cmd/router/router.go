package router

import (
	"net/http"

	"github.com/abhaysharma3021/go-api-template/cmd/api"
	"github.com/abhaysharma3021/go-api-template/internal/logger"
)

func NewRouter(log *logger.Logger) *http.ServeMux {
	mainMux := http.NewServeMux()

	// Subrouter for API
	apiMux := api.NewAPIRouter(log)
	mainMux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiMux))
	log.Info("Register api subrouter", "prefix", "/api/v1")

	return mainMux
}
