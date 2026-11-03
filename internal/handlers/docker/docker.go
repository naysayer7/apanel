package docker

import (
	"apanel/internal/collectors"
	"apanel/internal/helpers"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/client"
)

func ApiDockerInfoHandler(w http.ResponseWriter, r *http.Request) {
	apiClient, ok := getClient(w)
	if !ok {
		return
	}
	engine, err := dockerclient.GetEngine(r.Context(), apiClient)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadGateway, "Failed to connect to Docker", err.Error())
		return
	}
	json.NewEncoder(w).Encode(engine)
}

func getClient(w http.ResponseWriter) (*client.Client, bool) {
	apiClient, err := dockerclient.GetClient()
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create Docker client", err.Error())
		return nil, false
	}
	return apiClient, true
}

// decodeRequest decodes the JSON request body into request, writing an error response on failure.
func decodeRequest(w http.ResponseWriter, r *http.Request, request any) bool {
	if err := json.NewDecoder(r.Body).Decode(request); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Failed to decode request", err.Error())
		return false
	}
	return true
}

// writeRaw writes a JSON response received from the Docker daemon as is.
func writeRaw(w http.ResponseWriter, raw []byte, err error, message string) {
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, message, err.Error())
		return
	}
	w.Write(raw)
}

// runBatch calls fn for every id concurrently and joins the errors.
func runBatch(ids []string, fn func(id string) error) error {
	var wg sync.WaitGroup
	errs := make([]error, len(ids))
	for i, id := range ids {
		wg.Go(func() {
			if err := fn(id); err != nil {
				errs[i] = fmt.Errorf("%s: %w", id, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// containerNames maps container IDs to their names, using the collector's cached list.
func containerNames() map[string]string {
	containers := collectors.GetDockerData()
	names := make(map[string]string, len(containers))
	for id, c := range containers {
		name := id
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		names[id] = name
	}
	return names
}
