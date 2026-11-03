package collectors

import (
	"context"
	"log"
	"strings"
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
var dockerContainers = make(map[string]docker.ContainerSummary)
var dockerEvents = events.NewBroadcaster()

// StartDockerCollector starts a goroutine that lists Docker containers every 2 seconds and stores them in the dockerContainers variable.
func StartDockerCollector() {
	apiClient, err := docker.GetClient()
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

	go watchDockerEvents(apiClient)
}

func watchDockerEvents(apiClient *client.Client) {
	for {
		eventsChannel, errs := apiClient.Events(context.Background(), huevents.ListOptions{})
	receive:
		for {
			select {
			case event := <-eventsChannel:
				// Exec events are fired by healthchecks and don't change the container list
				if event.Type == huevents.ContainerEventType && !strings.HasPrefix(string(event.Action), "exec_") {
					refreshDockerContainers(apiClient)
				}
				dockerEvents.Publish(events.Message{
					Type:     event.Type,
					Action:   event.Action,
					Actor:    events.Actor{ID: event.Actor.ID, Attributes: event.Actor.Attributes},
					Scope:    event.Scope,
					Time:     event.Time,
					TimeNano: event.TimeNano,
				})
			case err := <-errs:
				// The stream is closed after an error, so it has to be reopened
				log.Printf("Error receiving Docker events: %v", err)
				break receive
			}
		}
		time.Sleep(1 * time.Second) // Wait before retrying
	}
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

// SubscribeDockerEvents returns a channel of Docker events and a function that cancels the subscription.
func SubscribeDockerEvents() (<-chan events.Message, func()) {
	return dockerEvents.Subscribe()
}
