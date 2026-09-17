package collectors

import (
	"context"
	"log"
	"sync"
	"time"

	"apanel/internal/collectors/docker"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/client"
)

var dockerMutex = &sync.Mutex{}
var dockerContainers []docker.ContainerSummary
var dockerEvents chan events.Message

// StartDockerCollector starts a goroutine that lists Docker containers every 2 seconds and stores them in the dockerContainers variable.
func StartDockerCollector() {
	apiClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		return
	}

	go func() {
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

	// Events
	go func() {
		dockerEvents = make(chan events.Message)
		for {
			events, errs := apiClient.Events(context.Background(), events.ListOptions{})
			for {
				select {
				case event := <-events:
					log.Printf("Received Docker event: %v", event)
					dockerEvents <- event
				case err := <-errs:
					if err != nil {
						log.Printf("Error receiving Docker events: %v", err)
						time.Sleep(1 * time.Second) // Wait before retrying
						break
					}
				}
			}
		}
	}()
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

func GetDockerEventsChannel() <-chan events.Message {
	return dockerEvents
}
