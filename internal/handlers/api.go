package handlers

import (
	"apanel/internal/collectors"
	"apanel/internal/handlers/docker"
	"apanel/internal/helpers"
	"apanel/internal/middleware"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/sensors"
)

type SystemStatsResponse struct {
	MemoryStats mem.VirtualMemoryStat `json:"memoryStats"`
	CPUUsage    []float64             `json:"cpuUsage"`
}

func RegisterApiHandlers(server *http.ServeMux) {
	limiter := middleware.MakeLimiter(10, 1*time.Second)
	server.HandleFunc("GET /api/host-info", apiMiddleware(apiHostInfoHandler, limiter))
	server.HandleFunc("GET /api/system-stats", apiMiddleware(apiCpuInfoHandler, limiter))
	server.HandleFunc("GET /api/sensors", apiMiddleware(apiSensorsHandler, limiter))
	server.HandleFunc("GET /api/io-counters", apiMiddleware(apiIOCountersHandler, limiter))
	server.HandleFunc("GET /api/docker/containers", apiMiddleware(docker.ApiDockerContainersSummaryHandler, limiter))
	server.HandleFunc("POST /api/docker/containers/start", apiMiddleware(docker.ApiDockerContainersStartHandler, limiter))
	server.HandleFunc("POST /api/docker/containers/stop", apiMiddleware(docker.ApiDockerContainersStopHandler, limiter))
}

func apiCpuInfoHandler(w http.ResponseWriter, r *http.Request) {
	memoryStats, err := mem.VirtualMemory()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get memory stats", err.Error())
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
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get system info", err.Error())
		return
	}
	json.NewEncoder(w).Encode(info)
}

func apiSensorsHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := sensors.SensorsTemperatures()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get sensor data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func apiIOCountersHandler(w http.ResponseWriter, r *http.Request) {
	pernic := r.URL.Query().Has("pernic")
	stats, err := net.IOCounters(pernic)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get I/O counters data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func apiMiddleware(next middleware.RequestHandler, limiter *middleware.Limiter) middleware.RequestHandler {
	cors := http.Header{
		"Access-Control-Allow-Origin": []string{"*"},
	}

	headers := http.Header{
		"Content-Type":                []string{"application/json"},
		"Accept":                      []string{"application/json"},
		"Access-Control-Allow-Origin": []string{"*"},
	}
	return middleware.PerformanceMiddleware(middleware.HeadersMiddleware(
		limiter.Middleware(
			middleware.GzipMiddleware(
				middleware.AuthMiddleware(
					middleware.HeadersMiddleware(next, headers),
				),
			),
		),
		cors,
	))
}
