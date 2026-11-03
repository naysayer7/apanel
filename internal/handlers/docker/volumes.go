package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"encoding/json"
	"log"
	"net/http"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/versions"
	"github.com/docker/docker/api/types/volume"
)

func ApiDockerVolumesHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	list, err := apiClient.VolumeList(r.Context(), volume.ListOptions{})
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to list volumes", err.Error())
		return
	}

	// Volume sizes are only reported by the disk usage endpoint
	sizes := make(map[string]int64)
	usage, err := apiClient.DiskUsage(r.Context(), types.DiskUsageOptions{Types: []types.DiskUsageObject{types.VolumeObject}})
	if err != nil {
		log.Printf("Error getting Docker volumes disk usage: %v", err)
	}
	for _, v := range usage.Volumes {
		if v.UsageData != nil {
			sizes[v.Name] = v.UsageData.Size
		}
	}

	names := containerNames()
	usedBy := make(map[string][]string)
	for id, c := range collectors.GetDockerData() {
		for _, m := range c.Mounts {
			if m.Name != "" {
				usedBy[m.Name] = append(usedBy[m.Name], names[id])
			}
		}
	}

	volumes := make([]dockerclient.VolumeSummary, 0, len(list.Volumes))
	for _, v := range list.Volumes {
		summary := dockerclient.FromVolume(*v)
		if size, ok := sizes[v.Name]; ok {
			summary.Size = size
		}
		if containers, ok := usedBy[v.Name]; ok {
			summary.Containers = containers
		}
		volumes = append(volumes, summary)
	}
	json.NewEncoder(w).Encode(volumes)
}

func ApiDockerVolumeInspectHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	_, raw, err := apiClient.VolumeInspectWithRaw(r.Context(), r.PathValue("name"))
	writeRaw(w, raw, err, "Failed to inspect volume")
}

func ApiDockerVolumesRemoveHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Names []string `json:"names"`
		Force bool     `json:"force"`
	}
	if !decodeRequest(w, r, &request) {
		return
	}
	apiClient, ok := getClient(w)
	if !ok {
		return
	}

	err := runBatch(request.Names, func(name string) error {
		return apiClient.VolumeRemove(r.Context(), name, request.Force)
	})
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to remove volumes", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

// ApiDockerVolumesPruneHandler removes all volumes not used by any container.
func ApiDockerVolumesPruneHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	engine, err := dockerclient.GetEngine(r.Context(), apiClient)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadGateway, "Failed to connect to Docker", err.Error())
		return
	}

	pruneFilters := filters.NewArgs()
	// Since API 1.42 Docker only prunes anonymous volumes unless "all" is set.
	// Podman always prunes all unused volumes and may reject the filter.
	if engine.Name == dockerclient.EngineDocker && versions.GreaterThanOrEqualTo(apiClient.ClientVersion(), "1.42") {
		pruneFilters.Add("all", "true")
	}
	report, err := apiClient.VolumesPrune(r.Context(), pruneFilters)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to prune volumes", err.Error())
		return
	}
	json.NewEncoder(w).Encode(PruneResponse{Deleted: len(report.VolumesDeleted), SpaceReclaimed: report.SpaceReclaimed})
}
