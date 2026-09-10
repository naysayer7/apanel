package handlers

import (
	"apanel/internal/collectors"
	"apanel/internal/middleware"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type SystemStatsResponse struct {
	MemoryStats mem.VirtualMemoryStat `json:"memoryStats"`
	CPUUsage    []float64             `json:"cpuUsage"`
}

func RegisterApiHandlers(server *http.ServeMux) {
	limiter := middleware.MakeLimiter(10, 1*time.Second)
	server.HandleFunc("GET /api/host-info", apiMiddleware(apiHostInfoHandler, limiter))
	server.HandleFunc("GET /api/system-stats", apiMiddleware(apiCpuInfoHandler, limiter))
}

func apiCpuInfoHandler(w http.ResponseWriter, r *http.Request) {
	memoryStats, err := mem.VirtualMemory()
	if err != nil {
		http.Error(w, "Failed to get memory stats", http.StatusInternalServerError)
		return
	}

	response := SystemStatsResponse{
		MemoryStats: *memoryStats,
		CPUUsage:    collectors.GetCpusLoad(),
	}

	json.NewEncoder(w).Encode(response)
}

func apiHostInfoHandler(w http.ResponseWriter, r *http.Request) {
	info, err := host.Info()
	if err != nil {
		http.Error(w, "Failed to get system info", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(info)
}

func apiMiddleware(next middleware.RequestHandler, limiter *middleware.Limiter) middleware.RequestHandler {
	cors := http.Header{
		"Access-Control-Allow-Origin": []string{"*"},
	}

	headers := http.Header{
		"Content-Type":                []string{"application/json"},
		"Access-Control-Allow-Origin": []string{"*"},
	}
	return middleware.HeadersMiddleware(
		limiter.Middleware(
			middleware.AuthMiddleware(
				middleware.HeadersMiddleware(next, headers),
			),
		),
		cors,
	)
}
