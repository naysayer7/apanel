package collectors

import (
	"context"
	"log"
	"sync"
	"time"

	"apanel/internal/collectors/docker"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

var dockerMutex = &sync.Mutex{}
var dockerContainers []docker.ContainerSummary

// StartDockerCollector starts a goroutine that lists Docker containers every 2 seconds and stores them in the dockerContainers variable.
func StartDockerCollector() {
	apiClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		return
	}

	go func() {
		defer apiClient.Close()
		for {
			containers, err := apiClient.ContainerList(
				context.Background(),
				container.ListOptions{All: true},
			)
			if err != nil {
				log.Printf("Error listing Docker containers: %v", err)
			} else {
				setDockerData(containers)
			}
			time.Sleep(2 * time.Second)
		}
	}()
	log.Println("Started Docker collector")
}

func setDockerData(containers []container.Summary) {
	summaries := make([]docker.ContainerSummary, 0, len(containers))
	for _, c := range containers {
		summaries = append(summaries, docker.FromSummary(c))
	}

	dockerMutex.Lock()
	defer dockerMutex.Unlock()
	dockerContainers = summaries
}

func GetDockerData() []docker.ContainerSummary {
	dockerMutex.Lock()
	defer dockerMutex.Unlock()
	return dockerContainers
}
