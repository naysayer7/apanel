package docker

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

func TestLogFileSize(t *testing.T) {
	const local = "unix:///var/run/docker.sock"
	dir := t.TempDir()
	path := filepath.Join(dir, "current.log")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if size, ok := logFileSize(local, path); !ok || size != 0 {
		t.Fatalf("empty log: got %d, %t", size, ok)
	}
	if err := os.WriteFile(path, []byte("hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if size, ok := logFileSize(local, path); !ok || size != 6 {
		t.Fatalf("updated log: got %d, %t", size, ok)
	}
	if _, ok := logFileSize("tcp://host:2376", path); ok {
		t.Error("used local path for remote engine")
	}
	for _, unavailable := range []string{"", dir, filepath.Join(dir, "missing.log")} {
		if _, ok := logFileSize(local, unavailable); ok {
			t.Errorf("unexpected size for %q", unavailable)
		}
	}
}

func logServer(t *testing.T, tty bool, logs http.HandlerFunc) *httptest.Server {
	t.Helper()
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/containers/demo/json"):
			fmt.Fprintf(w, `{"Id":"1234567890abcdef","Name":"/api-worker","Config":{"Tty":%t}}`, tty)
		case strings.HasSuffix(r.URL.Path, "/containers/1234567890abcdef/logs"):
			logs(w, r)
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(engine.Close)
	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+engine.Listener.Addr().String()), client.WithVersion("1.45"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cli.Close() })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("id", "demo")
		serveContainerLogs(w, r, cli)
	}))
	server.Client().Timeout = 5 * time.Second
	t.Cleanup(server.Close)
	return server
}

func TestContainerLogsFollow(t *testing.T) {
	closed := make(chan struct{})
	server := logServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("tail") != "100" || q.Get("follow") != "1" || q.Get("stdout") != "1" || q.Get("stderr") != "1" {
			t.Errorf("unexpected log options: %v", q)
		}
		io.WriteString(stdcopy.NewStdWriter(w, stdcopy.Stdout), "hello\n")
		io.WriteString(stdcopy.NewStdWriter(w, stdcopy.Stderr), "warning\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	})
	resp, err := server.Client().Get(server.URL + "?tail=100&follow=1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	const want = "hello\nwarning\n"
	got := make([]byte, len(want))
	if _, err := io.ReadFull(resp.Body, got); err != nil || string(got) != want {
		t.Fatalf("streamed %q, err %v", got, err)
	}
	resp.Body.Close()
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("Docker stream still open after disconnect")
	}
}

func TestContainerLogsDownload(t *testing.T) {
	const output = "one\r\ntwo without newline"
	server := logServer(t, true, func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("tail") != "all" || q.Has("follow") {
			t.Errorf("download must be a complete snapshot: %v", q)
		}
		io.WriteString(w, output)
	})
	resp, err := server.Client().Get(server.URL + "?download=1&follow=1&tail=100")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Content-Disposition"); got != "attachment; filename=api-worker-1234567890ab.log" {
		t.Errorf("unexpected disposition %q", got)
	}
	if got, err := io.ReadAll(resp.Body); err != nil || string(got) != output {
		t.Fatalf("downloaded %q, err %v", got, err)
	}
}

func TestContainerLogsStreams(t *testing.T) {
	server := logServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("stdout") == "1" {
			io.WriteString(stdcopy.NewStdWriter(w, stdcopy.Stdout), "output\n")
		}
		if q.Get("stderr") == "1" {
			io.WriteString(stdcopy.NewStdWriter(w, stdcopy.Stderr), "error\n")
		}
	})
	for stream, want := range map[string]string{
		"all": "output\nerror\n", "stdout": "output\n", "stderr": "error\n",
	} {
		for _, mode := range []string{"tail=100", "download=1"} {
			resp, err := server.Client().Get(server.URL + "?stream=" + stream + "&" + mode)
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil || string(got) != want {
				t.Errorf("%s %s: got %q, err %v", stream, mode, got, err)
			}
		}
	}
}

func TestContainerLogsRejectInvalidStream(t *testing.T) {
	server := logServer(t, true, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request for logs")
	})
	for _, stream := range []string{"unknown", "stdout", "stderr"} {
		resp, err := server.Client().Get(server.URL + "?stream=" + stream)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("stream=%q returned %d", stream, resp.StatusCode)
		}
	}
}

func TestContainerLogsInvalidTail(t *testing.T) {
	for _, value := range []string{"-1", "0", "5001", "all", ""} {
		w := httptest.NewRecorder()
		serveContainerLogs(w, httptest.NewRequest("GET", "/?tail="+value, nil), nil)
		if w.Code != http.StatusBadRequest {
			t.Errorf("tail=%q returned %d", value, w.Code)
		}
	}
}
