package handlers

import (
	"apanel/internal/helpers"
	"apanel/internal/middleware"
	"apanel/internal/systemd"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const logsHeartbeatInterval = 15 * time.Second

func registerSystemdHandlers(server *http.ServeMux, limiter *middleware.Limiter) {
	server.HandleFunc("GET /api/systemd/services", apiMiddleware(systemdListHandler, limiter, false))
	server.HandleFunc("GET /api/systemd/unit-files", apiMiddleware(systemdUnitFilesHandler, limiter, false))
	server.HandleFunc("GET /api/systemd/services/{name}", apiMiddleware(systemdDetailsHandler, limiter, false))
	server.HandleFunc("POST /api/systemd/services/{name}/{action}", apiMiddleware(systemdActionHandler, limiter, false))
	server.HandleFunc("GET /api/systemd/services/{name}/logs", apiMiddleware(systemdLogsHandler, limiter, false))
	server.HandleFunc("GET /api/systemd/services/{name}/logs/download", transferMiddleware(systemdDownloadHandler, limiter))
	// A stream: gzip would buffer it
	server.HandleFunc("GET /api/systemd/services/{name}/logs/follow", transferMiddleware(systemdFollowHandler, limiter))
}

// systemdError maps errors to statuses, never 403: the frontend takes it as an expired session.
func systemdError(w http.ResponseWriter, message string, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, systemd.ErrInvalidUnit), errors.Is(err, systemd.ErrInvalidScope), errors.Is(err, systemd.ErrInvalidAction):
		status = http.StatusBadRequest
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	case strings.Contains(err.Error(), "interactive authentication"):
		// systemd's message is about polkit, this says what to do
		message += ": not allowed, managing system services needs the panel to run as root " +
			`(e.g. "apanel connect --sudo")`
	}
	helpers.WriteErrorResponse(w, status, message, err.Error())
}

func scopeParam(w http.ResponseWriter, r *http.Request) (systemd.Scope, bool) {
	scope, err := systemd.ParseScope(r.URL.Query().Get("scope"))
	if err != nil {
		systemdError(w, "Invalid scope", err)
		return "", false
	}
	return scope, true
}

func systemdListHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	units, err := systemd.ListServices(r.Context(), scope)
	if err != nil {
		systemdError(w, "Failed to list services", err)
		return
	}
	json.NewEncoder(w).Encode(units)
}

// systemdUnitFilesHandler returns the startup states of the services, by name. It takes systemd
// much longer than the list, so the list is polled without them.
func systemdUnitFilesHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	states, err := systemd.UnitFileStates(r.Context(), scope)
	if err != nil {
		systemdError(w, "Failed to read the startup states", err)
		return
	}
	json.NewEncoder(w).Encode(states)
}

func systemdDetailsHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	details, err := systemd.GetDetails(r.Context(), scope, r.PathValue("name"))
	if err != nil {
		systemdError(w, "Failed to read the service", err)
		return
	}
	json.NewEncoder(w).Encode(details)
}

func systemdActionHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	action, name := r.PathValue("action"), r.PathValue("name")
	if err := systemd.Action(r.Context(), scope, action, name); err != nil {
		systemdError(w, fmt.Sprintf("Failed to %s %s", action, name), err)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

// priorityParam reads the maximum priority, everything by default.
func priorityParam(w http.ResponseWriter, r *http.Request) (int, bool) {
	value := r.URL.Query().Get("priority")
	if value == "" {
		return systemd.MaxPriority, true
	}
	priority, err := strconv.Atoi(value)
	if err != nil || priority < 0 || priority > systemd.MaxPriority {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Invalid priority", value)
		return 0, false
	}
	return priority, true
}

func systemdLogsHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	priority, ok := priorityParam(w, r)
	if !ok {
		return
	}
	lines, err := strconv.Atoi(r.URL.Query().Get("lines"))
	if err != nil {
		lines = 200
	}
	logs, err := systemd.ReadLogs(r.Context(), scope, r.PathValue("name"), lines, priority)
	if err != nil {
		systemdError(w, "Failed to read the logs", err)
		return
	}
	json.NewEncoder(w).Encode(logs)
}

type journalDownload struct {
	http.ResponseWriter
	started bool
}

func (d *journalDownload) Write(p []byte) (int, error) {
	d.started = true
	return d.ResponseWriter.Write(p)
}

func systemdDownloadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	priority, ok := priorityParam(w, r)
	if !ok {
		return
	}
	name := r.PathValue("name")
	filename := strings.ReplaceAll(name, `\`, "_") + ".log"
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	dst := &journalDownload{ResponseWriter: w}
	if err := systemd.ExportLogs(r.Context(), scope, name, priority, dst); err != nil {
		if r.Context().Err() != nil {
			return
		}
		// Never append an error message to a partial journal or report it as complete.
		if dst.started {
			panic(http.ErrAbortHandler)
		}
		w.Header().Del("Content-Disposition")
		w.Header().Set("Content-Type", "application/json")
		systemdError(w, "Failed to download the logs", err)
	}
}

// systemdFollowHandler streams new log entries as server-sent events. Every event's id is its
// journal cursor: a reconnecting EventSource sends it back as Last-Event-ID and the stream
// resumes right after it.
func systemdFollowHandler(w http.ResponseWriter, r *http.Request) {
	scope, ok := scopeParam(w, r)
	if !ok {
		return
	}
	priority, ok := priorityParam(w, r)
	if !ok {
		return
	}
	cursor := r.Header.Get("Last-Event-ID")
	if cursor == "" {
		cursor = r.URL.Query().Get("cursor")
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Streaming is not supported", "")
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	// Disables buffering in nginx, if the panel is behind one
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	// Entries and heartbeats are written from two goroutines
	var mutex sync.Mutex
	write := func(event string) error {
		mutex.Lock()
		defer mutex.Unlock()
		if _, err := fmt.Fprint(w, event); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	write(": connected\n\n")

	// Keeps idle streams open through proxies and tunnels, comments are ignored by EventSource
	ctx := r.Context()
	go func() {
		ticker := time.NewTicker(logsHeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				write(": ping\n\n")
			}
		}
	}()

	systemd.FollowLogs(ctx, scope, r.PathValue("name"), priority, cursor, func(entry systemd.LogEntry) error {
		data, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		// A cursor has no newlines, the JSON has none either
		return write(fmt.Sprintf("id: %s\ndata: %s\n\n", entry.Cursor, data))
	})
}
