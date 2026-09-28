package docker

import (
	"apanel/internal/collectors/docker/events"
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

type DockerWebSocketServer struct {
	DockerEvents <-chan events.Message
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

	for {
		select {
		case <-ctx.Done():
			return
		case event := <-s.DockerEvents:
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
