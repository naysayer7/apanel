package docker

import (
	"time"

	"github.com/docker/docker/api/types/network"
)

type NetworkSummary struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Scope      string            `json:"scope"`
	Created    time.Time         `json:"created"`
	Internal   bool              `json:"internal"`
	EnableIPv6 bool              `json:"enableIPv6"`
	Subnets    []Subnet          `json:"subnets"`
	Labels     map[string]string `json:"labels"`
	// Names of containers (running or not) attached to the network
	Containers []string `json:"containers"`
}

type Subnet struct {
	Subnet  string `json:"subnet"`
	Gateway string `json:"gateway,omitempty"`
}

// FromNetworkSummary converts a Docker SDK network summary into NetworkSummary.
func FromNetworkSummary(n network.Summary) NetworkSummary {
	subnets := make([]Subnet, 0, len(n.IPAM.Config))
	for _, c := range n.IPAM.Config {
		subnets = append(subnets, Subnet{Subnet: c.Subnet, Gateway: c.Gateway})
	}

	return NetworkSummary{
		ID:         n.ID,
		Name:       n.Name,
		Driver:     n.Driver,
		Scope:      n.Scope,
		Created:    n.Created,
		Internal:   n.Internal,
		EnableIPv6: n.EnableIPv6,
		Subnets:    subnets,
		Labels:     n.Labels,
		Containers: []string{},
	}
}
