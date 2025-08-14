package api

import (
	"net/http"

	"github.com/abhaysharma3021/go-api-template/internal/logger"
)

func NewAPIRouter(log *logger.Logger) *http.ServeMux {
	apiMux := http.NewServeMux()

	apiMux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	return apiMux
}
