package docker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/docker/docker/client"
)

// GetClient returns a shared Docker API client, created on first use.
var GetClient = sync.OnceValues(NewClient)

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

type EngineName = string

const (
	EngineDocker EngineName = "docker"
	EnginePodman EngineName = "podman"
)

type Engine struct {
	Name       EngineName `json:"name"`
	Version    string     `json:"version"`
	APIVersion string     `json:"apiVersion"`
	Host       string     `json:"host"`
}

// GetEngine asks the daemon which engine it is. Podman serves the same API,
// but differs in a few details (e.g. volume prune filters).
func GetEngine(ctx context.Context, cli *client.Client) (Engine, error) {
	v, err := cli.ServerVersion(ctx)
	if err != nil {
		return Engine{}, err
	}
	engine := Engine{Name: EngineDocker, Version: v.Version, APIVersion: v.APIVersion, Host: cli.DaemonHost()}
	for _, c := range v.Components {
		if strings.HasPrefix(c.Name, "Podman") {
			engine.Name = EnginePodman
			break
		}
	}
	return engine, nil
}
