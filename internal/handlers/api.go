package handlers

import (
	"apanel/internal/collectors"
	"apanel/internal/middleware"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v4/docker"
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
	server.HandleFunc("GET /api/docker", apiMiddleware(apiDockerHandler, limiter))
}

func apiCpuInfoHandler(w http.ResponseWriter, r *http.Request) {
	memoryStats, err := mem.VirtualMemory()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get memory stats", err.Error())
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
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get system info", err.Error())
		return
	}
	json.NewEncoder(w).Encode(info)
}

func apiSensorsHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := sensors.SensorsTemperatures()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get sensor data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func apiIOCountersHandler(w http.ResponseWriter, r *http.Request) {
	pernic := r.URL.Query().Has("pernic")
	stats, err := net.IOCounters(pernic)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get I/O counters data", err.Error())
		return
	}
	json.NewEncoder(w).Encode(stats)
}

func apiDockerHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := docker.GetDockerStat()
	if errors.Is(err, docker.ErrDockerNotAvailable) {
		writeErrorResponse(w, http.StatusServiceUnavailable, "Docker is not available on this system", "Docker is not available on this system")
		return
	} else if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get Docker stats", err.Error())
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

func writeErrorResponse(w http.ResponseWriter, statusCode int, message string, details string) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"message": message, "details": details})
}
