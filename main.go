package main

import (
	"apanel/internal/collectors"
	"apanel/internal/handlers"
	"fmt"
	"log"
	"net"
	"net/http"
)

const (
	PORT = 3000
)

func main() {
	go StartServer()
	collectors.StartLoadCollector()
	collectors.StartDockerCollector()
	select {}
}

func StartServer() {
	server := http.NewServeMux()
	handlers.RegisterStaticFiles("public", server)
	handlers.RegisterApiHandlers(server)

	addr := fmt.Sprintf("0.0.0.0:%d", PORT)
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		log.Fatal("Error starting listener:", err)
	}
	log.Printf("Starting server on http://localhost:%d\n", PORT)
	if err := http.Serve(ln, server); err != nil {
		log.Fatal("Error serving:", err)
	}
}
