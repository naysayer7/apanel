package handlers

import (
	"apanel/internal/collectors"
	"encoding/json"
	"net/http"

	"github.com/shirou/gopsutil/v4/mem"
)

type SystemStatsResponse struct {
	MemoryStats mem.VirtualMemoryStat `json:"memoryStats"`
	CPUUsage    []float64             `json:"cpuUsage"`
}

func RegisterApiHandlers(server *http.ServeMux) {
	server.HandleFunc("GET /api/system-stats", apiMiddleware(apiCpuInfoHandler))
}

func apiCpuInfoHandler(w http.ResponseWriter, r *http.Request) {
	memoryStats, err := mem.VirtualMemory()
	if err != nil {
		http.Error(w, "Failed to get memory stats", http.StatusInternalServerError)
		return
	}

	if err != nil {
		http.Error(w, "Failed to get CPU load", http.StatusInternalServerError)
		return
	}

	response := SystemStatsResponse{
		MemoryStats: *memoryStats,
		CPUUsage:    collectors.GetCpusLoad(),
	}

	json.NewEncoder(w).Encode(response)
}

func apiMiddleware(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next(w, r)
	})
}
