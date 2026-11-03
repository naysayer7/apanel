package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"encoding/json"
	"net/http"

	"github.com/docker/docker/api/types/container"
)

func ApiDockerContainersSummaryHandler(w http.ResponseWriter, r *http.Request) {
	stats := collectors.GetDockerData()
	json.NewEncoder(w).Encode(stats)
}

func ApiDockerContainerInspectHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	_, raw, err := apiClient.ContainerInspectWithRaw(r.Context(), r.PathValue("id"), false)
	writeRaw(w, raw, err, "Failed to inspect container")
}

// ApiDockerContainersActionHandler runs the action from the path ("start", "stop", "restart" or "remove")
// on every container listed in the request.
func ApiDockerContainersActionHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		IDs   []string `json:"ids"`
		Force bool     `json:"force"`
	}
	if !decodeRequest(w, r, &request) {
		return
	}
	apiClient, ok := getClient(w)
	if !ok {
		return
	}

	ctx := r.Context()
	var action func(id string) error
	switch r.PathValue("action") {
	case "start":
		action = func(id string) error { return apiClient.ContainerStart(ctx, id, container.StartOptions{}) }
	case "stop":
		action = func(id string) error { return apiClient.ContainerStop(ctx, id, container.StopOptions{}) }
	case "restart":
		action = func(id string) error { return apiClient.ContainerRestart(ctx, id, container.StopOptions{}) }
	case "remove":
		action = func(id string) error {
			return apiClient.ContainerRemove(ctx, id, container.RemoveOptions{Force: request.Force})
		}
	default:
		helpers.WriteErrorResponse(w, http.StatusNotFound, "Unknown container action", r.PathValue("action"))
		return
	}

	if err := runBatch(request.IDs, action); err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Container action failed", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}
