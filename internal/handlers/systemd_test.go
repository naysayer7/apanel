package handlers

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSystemdDownload(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "journalctl"), []byte(`#!/bin/sh
case "$*" in
  *missing.service*) echo "not found" >&2; exit 1;;
esac
printf '%s\n' "$@"
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for _, tc := range []struct {
		name, query, unit, priority string
		status                      int
	}{
		{"app.service", "", "--unit=app.service", "--priority=7", 200},
		{"job@1.service", "?scope=user&priority=4", "--user-unit=job@1.service", "--priority=4", 200},
		{"app.service", "?scope=bad", "", "", 400},
		{"--bad.service", "", "", "", 400},
		{"app.service", "?priority=8", "", "", 400},
		{"missing.service", "", "", "", 404},
	} {
		r := httptest.NewRequest("GET", "/logs/download"+tc.query, nil)
		r.SetPathValue("name", tc.name)
		w := httptest.NewRecorder()
		systemdDownloadHandler(w, r)
		if w.Code != tc.status {
			t.Errorf("%s%s: %d %s", tc.name, tc.query, w.Code, w.Body.String())
		}
		disposition := w.Header().Get("Content-Disposition")
		if tc.status != 200 {
			if disposition != "" {
				t.Errorf("attachment on error: %s", disposition)
			}
			continue
		}
		if !strings.Contains(disposition, tc.name+".log") || !strings.HasPrefix(disposition, "attachment;") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
			t.Error(w.Header())
		}
		args := w.Body.String()
		for _, want := range []string{tc.unit, tc.priority, "--output=short-iso", "--no-pager"} {
			if !strings.Contains(args, want+"\n") {
				t.Errorf("missing %s in %q", want, args)
			}
		}
		if strings.Contains(args, "--lines") || strings.Contains(args, "--follow") {
			t.Errorf("not a full export: %s", args)
		}
	}
}
