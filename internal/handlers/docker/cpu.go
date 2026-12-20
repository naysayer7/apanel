package docker

import (
	"apanel/internal/collectors"
	dockerclient "apanel/internal/collectors/docker"
	"context"
	"encoding/json"
	"github.com/docker/docker/client"
	"net/http"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
)

// One-shot samples avoid holding a streaming connection per container. The
// console compares consecutive readings, so no work runs when it is closed.
type cpuSample struct {
	Total uint64    `json:"total"`
	Read  time.Time `json:"read"`
}

func ApiDockerCPUHandler(w http.ResponseWriter, r *http.Request) {
	cli, ok := getClient(w)
	if !ok {
		return
	}
	json.NewEncoder(w).Encode(sampleCPU(r.Context(), cli, collectors.GetDockerData()))
}

func sampleCPU(parent context.Context, cli *client.Client, containers map[string]dockerclient.ContainerSummary) map[string]cpuSample {
	ctx, cancel := context.WithTimeout(parent, 2500*time.Millisecond)
	defer cancel()
	samples := make(map[string]cpuSample)
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
loop:
	for id, c := range containers {
		if c.State != dockerclient.StateRunning {
			continue
		}
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		wg.Go(func() {
			defer func() { <-slots }()
			result, err := cli.ContainerStatsOneShot(ctx, id)
			if err != nil {
				return
			}
			defer result.Body.Close()
			var stats container.StatsResponse
			if json.NewDecoder(result.Body).Decode(&stats) != nil || stats.Read.IsZero() {
				return
			}
			mu.Lock()
			samples[id] = cpuSample{stats.CPUStats.CPUUsage.TotalUsage, stats.Read}
			mu.Unlock()
		})
	}
	wg.Wait()
	return samples
}
