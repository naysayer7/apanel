package main

import (
	"apanel/internal/auth"
	"apanel/internal/collectors"
	"apanel/internal/config"
	"apanel/internal/handlers"
	"apanel/internal/updater"
	"apanel/internal/version"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
)

const (
	DEFAULT_LISTEN_ADDR = "127.0.0.1:3000"
	// Static files of the frontend, relative to the working directory
	PUBLIC_DIR = "public"
)

func main() {
	address := flag.String("addr", DEFAULT_LISTEN_ADDR, "Address to listen on")
	printVersion := flag.Bool("version", false, "Print the version and exit")
	flag.Parse()
	if *printVersion {
		fmt.Println(version.Version)
		return
	}
	config.Parse()
	auth.SetPassword(config.Cfg.Password)
	log.Printf("apanel %s", version.Version)

	go StartServer(*address)
	collectors.StartLoadCollector()
	collectors.StartNetworkCollector()
	collectors.StartDockerCollector()
	updater.StartAutoUpdater(PUBLIC_DIR, config.AutoUpdate)
	select {}
}

func StartServer(address string) {
	server := http.NewServeMux()
	handlers.RegisterStaticFiles(PUBLIC_DIR, server)
	handlers.RegisterApiHandlers(server, PUBLIC_DIR)

	ln, err := net.Listen("tcp4", address)
	if err != nil {
		log.Fatal("Error starting listener: ", err)
	}
	log.Printf("Starting server on http://%s\n", address)
	if err := http.Serve(ln, server); err != nil {
		log.Fatal("Error serving:", err)
	}
}
