package docker

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dockerclient "apanel/internal/collectors/docker"
	"github.com/docker/docker/client"
)

func TestSampleCPU(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("stream") != "0" || r.URL.Query().Get("one-shot") != "1" {
			t.Errorf("expected a single snapshot, got %s", r.URL)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/good/stats"):
			fmt.Fprint(w, `{"read":"2026-12-20T12:00:00Z","cpu_stats":{"cpu_usage":{"total_usage":123456789}}}`)
		case strings.HasSuffix(r.URL.Path, "/gone/stats"):
			http.NotFound(w, r)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer server.Close()
	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+server.Listener.Addr().String()), client.WithVersion("1.45"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	got := sampleCPU(t.Context(), cli, map[string]dockerclient.ContainerSummary{
		"good": {State: "running"}, "gone": {State: "running"}, "idle": {State: "exited"},
	})
	if len(got) != 1 || got["good"].Total != 123456789 || got["good"].Read.IsZero() {
		t.Fatalf("unexpected CPU samples: %v", got)
	}
}
