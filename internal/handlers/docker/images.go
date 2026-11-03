package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"bytes"
	"encoding/json"
	"net/http"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

func ApiDockerImagesHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	list, err := apiClient.ImageList(r.Context(), image.ListOptions{All: false})
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to list images", err.Error())
		return
	}

	names := containerNames()
	usedBy := make(map[string][]string)
	for id, c := range collectors.GetDockerData() {
		usedBy[c.ImageID] = append(usedBy[c.ImageID], names[id])
	}

	images := make([]dockerclient.ImageSummary, 0, len(list))
	for _, i := range list {
		summary := dockerclient.FromImageSummary(i)
		if containers, ok := usedBy[i.ID]; ok {
			summary.Containers = containers
		}
		images = append(images, summary)
	}
	json.NewEncoder(w).Encode(images)
}

func ApiDockerImageInspectHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	var raw bytes.Buffer
	_, err := apiClient.ImageInspect(r.Context(), r.PathValue("id"), client.ImageInspectWithRawResponse(&raw))
	writeRaw(w, raw.Bytes(), err, "Failed to inspect image")
}

// ApiDockerImagesRemoveHandler removes images by ID or reference.
// Removing a reference of an image with several tags only untags it.
func ApiDockerImagesRemoveHandler(w http.ResponseWriter, r *http.Request) {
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

	err := runBatch(request.IDs, func(id string) error {
		_, err := apiClient.ImageRemove(r.Context(), id, image.RemoveOptions{Force: request.Force, PruneChildren: true})
		return err
	})
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to remove images", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

type PruneResponse struct {
	Deleted        int    `json:"deleted"`
	SpaceReclaimed uint64 `json:"spaceReclaimed"`
}

// ApiDockerImagesPruneHandler removes dangling images, or all images without containers if "all" is set.
func ApiDockerImagesPruneHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		All bool `json:"all"`
	}
	if !decodeRequest(w, r, &request) {
		return
	}
	apiClient, ok := getClient(w)
	if !ok {
		return
	}

	pruneFilters := filters.NewArgs()
	if request.All {
		pruneFilters.Add("dangling", "false")
	}
	report, err := apiClient.ImagesPrune(r.Context(), pruneFilters)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to prune images", err.Error())
		return
	}
	json.NewEncoder(w).Encode(PruneResponse{Deleted: len(report.ImagesDeleted), SpaceReclaimed: report.SpaceReclaimed})
}
