package docker

import (
	"apanel/internal/collectors/docker/events"
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

type DockerWebSocketServer struct {
	// Subscribe returns a channel of Docker events and a function that cancels the subscription
	Subscribe func() (<-chan events.Message, func())
}

func (s *DockerWebSocketServer) EventsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Upgrading to WebSocket...")
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"http://localhost:3000", "http://localhost:5173"},
	})
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer c.CloseNow()
	ctx := c.CloseRead(r.Context())
	dockerEvents, unsubscribe := s.Subscribe()
	defer unsubscribe()

	for {
		select {
		case <-ctx.Done():
			return
		case event := <-dockerEvents:
			log.Printf("Sending Docker event to WebSocket: %s %s", event.Type, event.Action)
			json, err := json.Marshal(event)
			if err != nil {
				log.Printf("Failed to marshal event: %v", err)
				return
			}
			err = c.Write(ctx, websocket.MessageText, json)
			if err != nil {
				log.Printf("Failed to write event to WebSocket: %v", err)
				return
			}
		}
	}
}
