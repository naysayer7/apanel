package main

import (
	"apanel/internal/auth"
	"apanel/internal/collectors"
	"apanel/internal/config"
	"apanel/internal/connect"
	"apanel/internal/handlers"
	"apanel/internal/updater"
	"apanel/internal/version"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "set-password" {
		if len(os.Args) == 3 && (os.Args[2] == "-h" || os.Args[2] == "--help") {
			fmt.Println("Usage: apanel set-password [password]\nOmit the password to prompt or read one line from stdin. An empty password allows anyone to log in.")
			return
		}
		if err := setPassword(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Password saved. Restart the panel if it is running.")
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "connect" {
		os.Exit(connect.Main(os.Args[2:]))
	}

	address := flag.String("addr", "", "Override the configured listen address (default "+config.DefaultAddress+")")
	socket := flag.String("socket", "", "Listen on this Unix socket instead of -addr")
	printVersion := flag.Bool("version", false, "Print the version and exit")
	session := flag.Bool("session", false, "Session mode: log in with the token of -token-file instead of a password, "+
		"don't use config.json nor update automatically (used by \"apanel connect\")")
	tokenFile := flag.String("token-file", "", "With -session: file holding the one-time login token, deleted once read")
	removeExe := flag.Bool("remove-executable", false, "With -session: delete the executable once started")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: apanel [options]\n       apanel set-password [password]         set the login password (prompts if omitted)\n       apanel connect [options] [user@]host   run the panel on a server over SSH, see apanel connect -h\n\nOptions:\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *printVersion {
		fmt.Println(version.Version)
		return
	}
	log.Printf("apanel %s", version.Version)

	if *session {
		token, err := readToken(*tokenFile)
		if err != nil {
			log.Fatal("Error reading the login token: ", err)
		}
		auth.SetLoginToken(token)
		updater.Disable("This is a temporary session, update the installed panel or the binary it was started from")
		if *removeExe {
			removeExecutable()
		}
	} else {
		if err := config.Parse(); err != nil {
			log.Fatal("Error parsing config: ", err)
		}
	}

	var ln net.Listener
	var err error
	if *socket != "" {
		ln, err = listenUnix(*socket)
	} else {
		if *address == "" {
			*address = config.Address()
		}
		ln, err = net.Listen("tcp4", *address)
	}
	if err != nil {
		log.Fatal("Error starting listener: ", err)
	}
	if *session {
		exitWithSession(ln)
	}

	go StartServer(ln)
	collectors.StartLoadCollector()
	collectors.StartNetworkCollector()
	collectors.StartDockerCollector()
	if !*session {
		updater.StartAutoUpdater(config.AutoUpdate)
	}
	select {}
}

func StartServer(ln net.Listener) {
	server := http.NewServeMux()
	handlers.RegisterStaticFiles(server)
	handlers.RegisterApiHandlers(server)

	log.Printf("Starting server on %s", ln.Addr())
	// A closed listener means the session is ending, see exitWithSession
	if err := http.Serve(ln, server); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Fatal("Error serving:", err)
	}
}
