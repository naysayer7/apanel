package collectors

import (
	"context"
	"log"
	"sync"
	"time"

	"apanel/internal/collectors/docker"
	events "apanel/internal/collectors/docker/events"

	"github.com/docker/docker/api/types/container"
	huevents "github.com/docker/docker/api/types/events"
	"github.com/docker/docker/client"
)

var dockerMutex = &sync.Mutex{}
var dockerRefreshMutex = &sync.Mutex{}
var dockerContainers map[string]docker.ContainerSummary
var dockerEvents chan events.Message

// StartDockerCollector starts a goroutine that lists Docker containers every 2 seconds and stores them in the dockerContainers variable.
func StartDockerCollector() {
	dockerContainers = make(map[string]docker.ContainerSummary)
	apiClient, err := docker.NewClient()
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		return
	}

	go func() {
		for {
			refreshDockerContainers(apiClient)
			time.Sleep(2 * time.Second)
		}
	}()
	log.Println("Started Docker collector")

	// Events
	go func() {
		dockerEvents = make(chan events.Message)
		for {
			eventsChannel, errs := apiClient.Events(context.Background(), huevents.ListOptions{})
			for {
				select {
				case event := <-eventsChannel:
					if event.Type == huevents.ContainerEventType && event.Action == huevents.ActionCreate {
						refreshDockerContainers(apiClient)
					}
					dockerEvents <- events.Message{
						Type:     event.Type,
						Action:   event.Action,
						Actor:    events.Actor{ID: event.Actor.ID, Attributes: event.Actor.Attributes},
						Scope:    event.Scope,
						Time:     event.Time,
						TimeNano: event.TimeNano,
					}
				case err := <-errs:
					if err != nil {
						log.Printf("Error receiving Docker events: %v", err)
						time.Sleep(1 * time.Second) // Wait before retrying
					}
				}
			}
		}
	}()
}

func refreshDockerContainers(apiClient *client.Client) {
	dockerRefreshMutex.Lock()
	defer dockerRefreshMutex.Unlock()

	containers, err := apiClient.ContainerList(context.Background(), container.ListOptions{All: true})
	if err != nil {
		log.Printf("Error listing Docker containers: %v", err)
		return
	}
	setDockerData(containers)
}

func setDockerData(containers []container.Summary) {
	summaries := make(map[string]docker.ContainerSummary, len(containers))
	for _, c := range containers {
		summaries[c.ID] = docker.FromSummary(c)
	}

	dockerMutex.Lock()
	defer dockerMutex.Unlock()
	// Replace the map instead of modifying it: handlers may still be encoding the previous one
	dockerContainers = summaries
}

func GetDockerData() map[string]docker.ContainerSummary {
	dockerMutex.Lock()
	defer dockerMutex.Unlock()
	return dockerContainers
}

func GetDockerEventsChannel() <-chan events.Message {
	return dockerEvents
}
