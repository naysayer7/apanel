package docker

import (
	"apanel/internal/helpers"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

func ApiDockerContainerLogsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/json")
	if cli, ok := getClient(w); ok {
		serveContainerLogs(w, r, cli)
	}
}

func serveContainerLogs(w http.ResponseWriter, r *http.Request, cli *client.Client) {
	q := r.URL.Query()
	download := q.Get("download") == "1"
	opts := container.LogsOptions{ShowStdout: true, ShowStderr: true, Tail: "500"}
	switch q.Get("stream") {
	case "", "all":
	case "stdout":
		opts.ShowStderr = false
	case "stderr":
		opts.ShowStdout = false
	default:
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Expected all, stdout or stderr", "")
		return
	}
	if download {
		opts.Tail = "all"
	} else {
		opts.Follow = q.Get("follow") == "1"
		if q.Has("tail") {
			n, err := strconv.Atoi(q.Get("tail"))
			if err != nil || n < 1 || n > 5000 {
				helpers.WriteErrorResponse(w, http.StatusBadRequest, "Expected 1 to 5000 log lines", "")
				return
			}
			opts.Tail = strconv.Itoa(n)
		}
	}

	ctx := r.Context()
	info, err := cli.ContainerInspect(ctx, r.PathValue("id"))
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadGateway, "Failed to inspect container", err.Error())
		return
	}
	tty := info.Config != nil && info.Config.Tty
	if tty && (!opts.ShowStdout || !opts.ShowStderr) {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "TTY combines stdout and stderr", "")
		return
	}
	stream, err := cli.ContainerLogs(ctx, info.ID, opts)
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadGateway, "Failed to read container logs", err.Error())
		return
	}
	defer stream.Close()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if download {
		prefix := strings.TrimPrefix(info.Name, "/")
		if prefix == "" {
			prefix = "container"
		}
		name := fmt.Sprintf("%s-%.12s.log", prefix, info.ID)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	} else if size, ok := logFileSize(cli.DaemonHost(), info.LogPath); ok {
		w.Header().Set("X-Log-File-Size", strconv.FormatInt(size, 10))
	}
	var dst io.Writer = w
	if opts.Follow {
		w.Header().Set("X-Accel-Buffering", "no")
		controller := http.NewResponseController(w)
		if err := controller.Flush(); err != nil {
			return
		}
		dst = liveLogWriter{w, controller}
	}

	// TTY logs are raw. Otherwise Docker frames stdout and stderr separately.
	if tty {
		_, err = io.Copy(dst, stream)
	} else {
		_, err = stdcopy.StdCopy(dst, dst, stream)
	}
	if err != nil && ctx.Err() == nil {
		// A partial download must not look like a successfully completed file.
		panic(http.ErrAbortHandler)
	}
}

// LogPath belongs to the daemon's filesystem. Only report the active file,
// which can differ in size from a filtered download or a rotated log history.
func logFileSize(host, path string) (int64, bool) {
	if !strings.HasPrefix(host, "unix://") || !filepath.IsAbs(path) {
		return 0, false
	}
	file, err := os.Lstat(path)
	if err != nil || !file.Mode().IsRegular() {
		return 0, false
	}
	return file.Size(), true
}

type liveLogWriter struct {
	io.Writer
	controller *http.ResponseController
}

func (w liveLogWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err == nil {
		err = w.controller.Flush()
	}
	return n, err
}
