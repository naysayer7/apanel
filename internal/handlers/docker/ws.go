package docker

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
	"github.com/docker/docker/api/types/events"
)

type DockerWebSocketServer struct {
	DockerEvents <-chan events.Message
}

func (s *DockerWebSocketServer) Handler(w http.ResponseWriter, r *http.Request) {
	log.Println("Upgrading to WebSocket...")
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"http://localhost:3000", "http://localhost:5173"},
	})
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer c.CloseNow()
	ctx := context.Background()

	for {
		select {
		case event := <-s.DockerEvents:
			log.Printf("Sending Docker event to WebSocket: %v", event)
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
