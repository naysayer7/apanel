package docker

import (
	"github.com/docker/docker/api/types/volume"
)

type VolumeSummary struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Mountpoint string            `json:"mountpoint"`
	Scope      string            `json:"scope"`
	CreatedAt  string            `json:"createdAt,omitempty"`
	Labels     map[string]string `json:"labels"`
	// Size in bytes, -1 if unknown
	Size int64 `json:"size"`
	// Names of containers (running or not) using the volume
	Containers []string `json:"containers"`
}

// FromVolume converts a Docker SDK volume into VolumeSummary.
func FromVolume(v volume.Volume) VolumeSummary {
	size := int64(-1)
	if v.UsageData != nil {
		size = v.UsageData.Size
	}

	return VolumeSummary{
		Name:       v.Name,
		Driver:     v.Driver,
		Mountpoint: v.Mountpoint,
		Scope:      v.Scope,
		CreatedAt:  v.CreatedAt,
		Labels:     v.Labels,
		Size:       size,
		Containers: []string{},
	}
}
