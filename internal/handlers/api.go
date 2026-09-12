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

var corsHeaders = http.Header{
	"Access-Control-Allow-Origin":  []string{"*"},
	"Access-Control-Allow-Methods": []string{"GET, POST, PUT, DELETE, OPTIONS"},
	"Access-Control-Allow-Headers": []string{"Content-Type, Accept"},
	"Access-Control-Max-Age":       []string{"3600"},
}

type SystemStatsResponse struct {
	MemoryStats mem.VirtualMemoryStat `json:"memoryStats"`
	CPUUsage    []float64             `json:"cpuUsage"`
}

func RegisterApiHandlers(server *http.ServeMux) {
	limiter := middleware.MakeLimiter(10, 1*time.Second)
	// Preflight requests are answered before the rest of the chain, so they are
	// not rate limited and don't need a matching route per endpoint.
	server.HandleFunc("OPTIONS /api/", middleware.CorsMiddleware(notFoundHandler, corsHeaders))
	server.HandleFunc("GET /api/host-info", apiMiddleware(hostInfoHandler, limiter))
	server.HandleFunc("GET /api/system-stats", apiMiddleware(cpuInfoHandler, limiter))
	server.HandleFunc("GET /api/sensors", apiMiddleware(sensorsHandler, limiter))
	server.HandleFunc("GET /api/io-counters", apiMiddleware(ioCountersHandler, limiter))
	server.HandleFunc("GET /api/docker/containers", apiMiddleware(docker.ApiDockerContainersSummaryHandler, limiter))
	server.HandleFunc("POST /api/docker/containers/start", apiMiddleware(docker.ApiDockerContainersStartHandler, limiter))
	server.HandleFunc("POST /api/docker/containers/stop", apiMiddleware(docker.ApiDockerContainersStopHandler, limiter))
}

func cpuInfoHandler(w http.ResponseWriter, r *http.Request) {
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

func hostInfoHandler(w http.ResponseWriter, r *http.Request) {
	info, err := host.Info()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get system info", err.Error())
		return
	}
	json.NewEncoder(w).Encode(info)
}

func sensorsHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := sensors.SensorsTemperatures()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get sensor data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func ioCountersHandler(w http.ResponseWriter, r *http.Request) {
	pernic := r.URL.Query().Has("pernic")
	stats, err := net.IOCounters(pernic)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get I/O counters data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	helpers.WriteErrorResponse(w, http.StatusNotFound, "Not found", "")
}

func apiMiddleware(next middleware.RequestHandler, limiter *middleware.Limiter) middleware.RequestHandler {
	headers := http.Header{
		"Content-Type": []string{"application/json"},
	}
	return middleware.PerformanceMiddleware(middleware.CorsMiddleware(
		limiter.Middleware(
			middleware.GzipMiddleware(
				middleware.AuthMiddleware(
					middleware.HeadersMiddleware(next, headers),
				),
			),
		),
		corsHeaders,
	))
}
