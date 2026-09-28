package docker

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/docker/docker/client"
)

// NewClient creates a Docker API client. It respects DOCKER_HOST if set,
// otherwise it looks for a Docker or Podman (Docker-compatible) socket.
func NewClient() (*client.Client, error) {
	opts := []client.Opt{client.FromEnv, client.WithAPIVersionNegotiation()}
	if os.Getenv("DOCKER_HOST") == "" {
		if host := detectHost(); host != "" {
			opts = append(opts, client.WithHost(host))
		}
	}
	return client.NewClientWithOpts(opts...)
}

func detectHost() string {
	candidates := []string{"/var/run/docker.sock"}
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		candidates = append(candidates, filepath.Join(runtimeDir, "podman", "podman.sock"))
	}
	candidates = append(candidates,
		fmt.Sprintf("/run/user/%d/podman/podman.sock", os.Getuid()),
		"/run/podman/podman.sock",
	)

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return "unix://" + path
		}
	}
	return ""
}
