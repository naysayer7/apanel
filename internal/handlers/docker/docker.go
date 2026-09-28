package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"encoding/json"
	"log"
	"net/http"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/api/types/container"
)

func ApiDockerContainersSummaryHandler(w http.ResponseWriter, r *http.Request) {
	stats := collectors.GetDockerData()
	json.NewEncoder(w).Encode(stats)
}

func ApiDockerContainersStartHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ContainerID string `json:"containerId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Failed to decode request", err.Error())
		return
	}

	apiClient, err := dockerclient.NewClient()
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create Docker client", err.Error())
		return
	}

	apiClient.ContainerStart(r.Context(), request.ContainerID, container.StartOptions{})
}

func ApiDockerContainersStopHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ContainerID string `json:"containerId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Failed to decode request", err.Error())
		return
	}

	apiClient, err := dockerclient.NewClient()
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create Docker client", err.Error())
		return
	}

	apiClient.ContainerStop(r.Context(), request.ContainerID, container.StopOptions{})
}
