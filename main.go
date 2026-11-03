package main

import (
	"apanel/internal/auth"
	"apanel/internal/collectors"
	"apanel/internal/config"
	"apanel/internal/handlers"
	"flag"
	"log"
	"net"
	"net/http"
)

const (
	DEFAULT_LISTEN_ADDR = "127.0.0.1:3000"
)

func main() {
	address := flag.String("addr", DEFAULT_LISTEN_ADDR, "Address to listen on")
	config.Parse()
	flag.Parse()
	auth.SetPassword(config.Cfg.Password)

	go StartServer(*address)
	collectors.StartLoadCollector()
	collectors.StartNetworkCollector()
	collectors.StartDockerCollector()
	select {}
}

func StartServer(address string) {
	server := http.NewServeMux()
	handlers.RegisterStaticFiles("public", server)
	handlers.RegisterApiHandlers(server)

	ln, err := net.Listen("tcp4", address)
	if err != nil {
		log.Fatal("Error starting listener: ", err)
	}
	log.Printf("Starting server on http://%s\n", address)
	if err := http.Serve(ln, server); err != nil {
		log.Fatal("Error serving:", err)
	}
}
