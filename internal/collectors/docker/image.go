package docker

import (
	"github.com/docker/docker/api/types/image"
)

type ImageSummary struct {
	ID          string            `json:"id"`
	ParentID    string            `json:"parentId,omitempty"`
	RepoTags    []string          `json:"repoTags"`
	RepoDigests []string          `json:"repoDigests"`
	Created     int64             `json:"created"`
	Size        int64             `json:"size"`
	Labels      map[string]string `json:"labels"`
	// Names of containers (running or not) created from the image
	Containers []string `json:"containers"`
}

// FromImageSummary converts a Docker SDK image summary into ImageSummary.
// Docker marks untagged images with "<none>:<none>", Podman leaves the list empty,
// so the placeholder is dropped to make both look the same.
func FromImageSummary(i image.Summary) ImageSummary {
	repoTags := make([]string, 0, len(i.RepoTags))
	for _, tag := range i.RepoTags {
		if tag != "<none>:<none>" {
			repoTags = append(repoTags, tag)
		}
	}
	repoDigests := make([]string, 0, len(i.RepoDigests))
	for _, digest := range i.RepoDigests {
		if digest != "<none>@<none>" {
			repoDigests = append(repoDigests, digest)
		}
	}

	return ImageSummary{
		ID:          i.ID,
		ParentID:    i.ParentID,
		RepoTags:    repoTags,
		RepoDigests: repoDigests,
		Created:     i.Created,
		Size:        i.Size,
		Labels:      i.Labels,
		Containers:  []string{},
	}
}
