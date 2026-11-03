package docker

import (
	"apanel/internal/collectors/docker/mount"
	"slices"

	"github.com/docker/docker/api/types/container"
)

type ContainerSummary struct {
	ID         string            `json:"id"`
	Names      []string          `json:"names"`
	Image      string            `json:"image"`
	ImageID    string            `json:"imageId"`
	Command    string            `json:"command"`
	Created    int64             `json:"created"`
	Ports      []Port            `json:"ports"`
	SizeRw     int64             `json:"sizeRw,omitempty"`
	SizeRootFs int64             `json:"sizeRootFs,omitempty"`
	Labels     map[string]string `json:"labels"`
	State      ContainerState    `json:"state"`
	Status     string            `json:"status"`
	HostConfig HostConfig        `json:"hostConfig"`
	// Names of the networks the container is attached to
	Networks []string     `json:"networks"`
	Mounts   []MountPoint `json:"mounts"`
}

type HostConfig struct {
	NetworkMode string            `json:"networkMode,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

type ContainerState = string

const (
	StateCreated    ContainerState = "created"
	StateRunning    ContainerState = "running"
	StatePaused     ContainerState = "paused"
	StateRestarting ContainerState = "restarting"
	StateRemoving   ContainerState = "removing"
	StateExited     ContainerState = "exited"
	StateDead       ContainerState = "dead"
)

type Port struct {
	IP          string `json:"ip,omitempty"`
	PrivatePort uint16 `json:"privatePort"`
	PublicPort  uint16 `json:"publicPort,omitempty"`
	Type        string `json:"type"`
}

type MountPoint struct {
	Type        mount.Type        `json:"type,omitempty"`
	Name        string            `json:"name,omitempty"`
	Source      string            `json:"source"`
	Destination string            `json:"destination"`
	Driver      string            `json:"driver,omitempty"`
	Mode        string            `json:"mode"`
	RW          bool              `json:"rw"`
	Propagation mount.Propagation `json:"propagation"`
}

// FromSummary converts a Docker SDK container summary into ContainerSummary.
func FromSummary(c container.Summary) ContainerSummary {
	ports := make([]Port, 0, len(c.Ports))
	for _, p := range c.Ports {
		ports = append(ports, Port{
			IP:          p.IP,
			PrivatePort: p.PrivatePort,
			PublicPort:  p.PublicPort,
			Type:        p.Type,
		})
	}

	mounts := make([]MountPoint, 0, len(c.Mounts))
	for _, m := range c.Mounts {
		mounts = append(mounts, MountPoint{
			Type:        mount.Type(m.Type),
			Name:        m.Name,
			Source:      m.Source,
			Destination: m.Destination,
			Driver:      m.Driver,
			Mode:        m.Mode,
			RW:          m.RW,
			Propagation: mount.Propagation(m.Propagation),
		})
	}

	networks := []string{}
	if c.NetworkSettings != nil {
		for name := range c.NetworkSettings.Networks {
			networks = append(networks, name)
		}
		slices.Sort(networks)
	}

	return ContainerSummary{
		ID:         c.ID,
		Names:      c.Names,
		Image:      c.Image,
		ImageID:    c.ImageID,
		Command:    c.Command,
		Created:    c.Created,
		Ports:      ports,
		SizeRw:     c.SizeRw,
		SizeRootFs: c.SizeRootFs,
		Labels:     c.Labels,
		State:      ContainerState(c.State),
		Status:     c.Status,
		HostConfig: HostConfig{
			NetworkMode: c.HostConfig.NetworkMode,
			Annotations: c.HostConfig.Annotations,
		},
		Networks: networks,
		Mounts:   mounts,
	}
}
