package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"encoding/json"
	"net/http"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/api/types/network"
)

func ApiDockerNetworksHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	list, err := apiClient.NetworkList(r.Context(), network.ListOptions{})
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to list networks", err.Error())
		return
	}

	// Docker doesn't list attached containers, so they are taken from the containers instead
	names := containerNames()
	usedBy := make(map[string][]string)
	for id, c := range collectors.GetDockerData() {
		for _, n := range c.Networks {
			usedBy[n] = append(usedBy[n], names[id])
		}
	}

	networks := make([]dockerclient.NetworkSummary, 0, len(list))
	for _, n := range list {
		summary := dockerclient.FromNetworkSummary(n)
		if containers, ok := usedBy[n.Name]; ok {
			summary.Containers = containers
		}
		networks = append(networks, summary)
	}
	json.NewEncoder(w).Encode(networks)
}

func ApiDockerNetworkInspectHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	_, raw, err := apiClient.NetworkInspectWithRaw(r.Context(), r.PathValue("id"), network.InspectOptions{})
	writeRaw(w, raw, err, "Failed to inspect network")
}
