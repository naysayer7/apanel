package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

// Session mode runs the panel for the length of an SSH session (see "apanel connect"):
// it logs in with a one-time token instead of a password and doesn't touch config.json.

const minTokenLength = 32

// readToken reads the one-time login token and deletes its file, so that it can't be read twice.
func readToken(path string) (string, error) {
	if path == "" {
		return "", errors.New("-session needs -token-file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if err := os.Remove(path); err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if len(token) < minTokenLength {
		return "", fmt.Errorf("the token must be at least %d characters long", minTokenLength)
	}
	return token, nil
}

// listenUnix listens on a Unix socket only its owner can connect to. When started with sudo,
// the socket is given to the invoking user, who connects to it through SSH.
func listenUnix(path string) (net.Listener, error) {
	// sun_path of sockaddr_un holds 108 bytes including the terminating zero
	const maxSocketPath = 107
	if len(path) > maxSocketPath {
		return nil, fmt.Errorf("socket path %q is longer than %d bytes", path, maxSocketPath)
	}
	// Let bind reject occupied paths, including stale sockets.
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		ln.Close()
		return nil, err
	}
	if os.Getuid() == 0 {
		uid, errUID := strconv.Atoi(os.Getenv("SUDO_UID"))
		gid, errGID := strconv.Atoi(os.Getenv("SUDO_GID"))
		if errUID == nil && errGID == nil {
			if err := os.Chown(path, uid, gid); err != nil {
				ln.Close()
				return nil, err
			}
		}
	}
	return ln, nil
}

// removeExecutable deletes the running binary: Linux keeps it alive until the process exits,
// and nothing is left behind even if the cleanup of the session never runs.
func removeExecutable() {
	exe, err := os.Executable()
	if err == nil {
		err = os.Remove(exe)
	}
	if err != nil {
		log.Printf("Failed to remove the executable: %v", err)
	}
}

// exitWithSession closes the listener, which removes a Unix socket, and exits when the session ends:
//   - SIGHUP when the SSH connection with a terminal drops, SIGINT on Ctrl+C in that terminal
//   - end of stdin when SSH runs without a terminal: the connection closing is the only sign
func exitWithSession(ln net.Listener) {
	exit := func(reason string) {
		log.Printf("%s, exiting", reason)
		ln.Close()
		os.Exit(0)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		exit(fmt.Sprintf("Received %v", <-signals))
	}()

	// Reading a terminal would take the user's input, so only pipes are watched
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice == 0 {
		go func() {
			io.Copy(io.Discard, os.Stdin)
			exit("Session input closed")
		}()
	}
}
