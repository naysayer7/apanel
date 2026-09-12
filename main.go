package main

import (
	"apanel/internal/collectors"
	"apanel/internal/handlers"
	"log"
	"net"
	"net/http"
)

const (
	LISTEN_ADDR = "127.0.0.1:3000"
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

	ln, err := net.Listen("tcp4", LISTEN_ADDR)
	if err != nil {
		log.Fatal("Error starting listener:", err)
	}
	log.Printf("Starting server on http://%s\n", LISTEN_ADDR)
	if err := http.Serve(ln, server); err != nil {
		log.Fatal("Error serving:", err)
	}
}
