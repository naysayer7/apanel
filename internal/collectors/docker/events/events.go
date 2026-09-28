package events

import huevents "github.com/docker/docker/api/types/events"

type Message struct {
	Type   huevents.Type   `json:"type"`
	Action huevents.Action `json:"action"`
	Actor  Actor           `json:"actor"`
	// Engine events are local scope. Cluster events are swarm scope.
	Scope string `json:"scope,omitempty"`

	Time     int64 `json:"time,omitempty"`
	TimeNano int64 `json:"timeNano,omitempty"`
}

type Actor struct {
	ID         string            `json:"id"`
	Attributes map[string]string `json:"attributes"`
}
