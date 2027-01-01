package handlers

import (
	"apanel/internal/auth"
	"apanel/internal/collectors"
	"apanel/internal/collectors/cron"
	"apanel/internal/collectors/processes"
	"apanel/internal/collectors/sensors"
	"apanel/internal/collectors/sockets"
	"apanel/internal/config"
	"apanel/internal/files"
	"apanel/internal/handlers/docker"
	"apanel/internal/helpers"
	"apanel/internal/middleware"
	"apanel/internal/updater"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type SystemStatsResponse struct {
	MemoryStats mem.VirtualMemoryStat `json:"memoryStats"`
	CPUUsage    []float64             `json:"cpuUsage"`
}

func RegisterApiHandlers(server *http.ServeMux) {
	dockerWsServer := &docker.DockerWebSocketServer{
		Subscribe: collectors.SubscribeDockerEvents,
	}
	limiter := middleware.MakeLimiter(10, 1*time.Second)

	server.HandleFunc("POST /api/auth/password", apiMiddleware(passwordHandler, limiter, false))
	server.HandleFunc("POST /api/auth", apiMiddleware(authHandler, limiter, true))
	// Opened by the browser directly, so it answers with a redirect or plain text instead of JSON
	server.HandleFunc("GET /api/auth/token", limiter.Middleware(tokenAuthHandler))
	server.HandleFunc("GET /api/host-info", apiMiddleware(hostInfoHandler, limiter, false))
	server.HandleFunc("GET /api/system-stats", apiMiddleware(cpuInfoHandler, limiter, false))
	server.HandleFunc("GET /api/sensors", apiMiddleware(sensorsHandler, limiter, false))
	server.HandleFunc("GET /api/network/interfaces", apiMiddleware(networkInterfacesHandler, limiter, false))
	server.HandleFunc("GET /api/network/sockets", apiMiddleware(socketsHandler, limiter, false))
	server.HandleFunc("GET /api/processes", apiMiddleware(processesHandler, limiter, false))
	server.HandleFunc("POST /api/processes/signal", apiMiddleware(processSignalHandler, limiter, false))
	server.HandleFunc("GET /api/cron", apiMiddleware(cronHandler, limiter, false))
	registerSystemdHandlers(server, limiter)
	server.HandleFunc("GET /api/files", apiMiddleware(filesListHandler, limiter, false))
	// Transfers skip the gzip and JSON middlewares: they stream files, which may also be large
	server.HandleFunc("GET /api/files/download", transferMiddleware(filesDownloadHandler, limiter))
	server.HandleFunc("POST /api/files/upload", transferMiddleware(filesUploadHandler, limiter))
	server.HandleFunc("POST /api/files/delete", apiMiddleware(filesDeleteHandler, limiter, false))
	// Without the slow request warning: measuring a large tree takes long by nature
	server.HandleFunc("GET /api/files/usage", transferMiddleware(filesUsageHandler, limiter))
	// Not rate limited: a folder of images loads one thumbnail per file at once
	server.HandleFunc("GET /api/files/preview", middleware.AuthMiddleware(filesPreviewHandler))
	server.HandleFunc("GET /api/update", apiMiddleware(updateStatusHandler, limiter, false))
	server.HandleFunc("POST /api/update/apply", apiMiddleware(updateApplyHandler, limiter, false))
	server.HandleFunc("POST /api/update/auto", apiMiddleware(updateAutoHandler, limiter, false))
	server.HandleFunc("GET /api/docker/info", apiMiddleware(docker.ApiDockerInfoHandler, limiter, false))
	server.HandleFunc("GET /api/docker/cpu", apiMiddleware(docker.ApiDockerCPUHandler, limiter, false))
	server.HandleFunc("GET /api/docker/containers", apiMiddleware(docker.ApiDockerContainersSummaryHandler, limiter, false))
	server.HandleFunc("GET /api/docker/containers/{id}", apiMiddleware(docker.ApiDockerContainerInspectHandler, limiter, false))
	server.HandleFunc("GET /api/docker/containers/{id}/logs", transferMiddleware(docker.ApiDockerContainerLogsHandler, limiter))
	server.HandleFunc("POST /api/docker/containers/{action}", apiMiddleware(docker.ApiDockerContainersActionHandler, limiter, false))
	server.HandleFunc("GET /api/docker/images", apiMiddleware(docker.ApiDockerImagesHandler, limiter, false))
	server.HandleFunc("GET /api/docker/images/{id}", apiMiddleware(docker.ApiDockerImageInspectHandler, limiter, false))
	server.HandleFunc("POST /api/docker/images/remove", apiMiddleware(docker.ApiDockerImagesRemoveHandler, limiter, false))
	server.HandleFunc("POST /api/docker/images/prune", apiMiddleware(docker.ApiDockerImagesPruneHandler, limiter, false))
	server.HandleFunc("GET /api/docker/volumes", apiMiddleware(docker.ApiDockerVolumesHandler, limiter, false))
	server.HandleFunc("GET /api/docker/volumes/{name}", apiMiddleware(docker.ApiDockerVolumeInspectHandler, limiter, false))
	server.HandleFunc("POST /api/docker/volumes/remove", apiMiddleware(docker.ApiDockerVolumesRemoveHandler, limiter, false))
	server.HandleFunc("POST /api/docker/volumes/prune", apiMiddleware(docker.ApiDockerVolumesPruneHandler, limiter, false))
	server.HandleFunc("GET /api/docker/networks", apiMiddleware(docker.ApiDockerNetworksHandler, limiter, false))
	server.HandleFunc("GET /api/docker/networks/{id}", apiMiddleware(docker.ApiDockerNetworkInspectHandler, limiter, false))
	server.HandleFunc("GET /api/docker/events", middleware.AuthMiddleware(dockerWsServer.EventsHandler))
}

func cpuInfoHandler(w http.ResponseWriter, r *http.Request) {
	memoryStats, err := mem.VirtualMemory()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get memory stats", err.Error())
		return
	}

	response := SystemStatsResponse{
		MemoryStats: *memoryStats,
		CPUUsage:    collectors.GetCpusLoad(),
	}

	json.NewEncoder(w).Encode(response)
}

func hostInfoHandler(w http.ResponseWriter, r *http.Request) {
	info, err := host.Info()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get system info", err.Error())
		return
	}
	json.NewEncoder(w).Encode(struct {
		*host.InfoStat
		TemporarySession bool `json:"temporarySession"`
	}{info, !config.PasswordEnabled()})
}

func sensorsHandler(w http.ResponseWriter, r *http.Request) {
	chips, err := sensors.List()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to read sensors", err.Error())
		return
	}
	json.NewEncoder(w).Encode(chips)
}

func networkInterfacesHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(collectors.GetNetworkInterfaces())
}

func socketsHandler(w http.ResponseWriter, r *http.Request) {
	list, err := sockets.List()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to list sockets", err.Error())
		return
	}
	json.NewEncoder(w).Encode(list)
}

func processesHandler(w http.ResponseWriter, r *http.Request) {
	snapshot, err := processes.List()
	if err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to list processes", err.Error())
		return
	}
	json.NewEncoder(w).Encode(snapshot)
}

func processSignalHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID    int    `json:"pid"`
		Signal string `json:"signal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}
	if err := processes.Signal(req.PID, req.Signal); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Failed to send signal", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

func cronHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(cron.List())
}

type UpdateStatusResponse struct {
	updater.Status
	AutoUpdate bool `json:"autoUpdate"`
}

// updateStatusHandler returns the update status, "?check" checks GitHub instead of using the last result.
func updateStatusHandler(w http.ResponseWriter, r *http.Request) {
	status := updater.GetStatus(r.Context(), r.URL.Query().Has("check"))
	json.NewEncoder(w).Encode(UpdateStatusResponse{Status: status, AutoUpdate: config.AutoUpdate()})
}

func updateApplyHandler(w http.ResponseWriter, r *http.Request) {
	// Not the request context: leaving the page mustn't abort the update halfway
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := updater.Apply(ctx); err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Update failed", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Updated, restarting"})
	// Let the response reach the client before the process is replaced
	go func() {
		time.Sleep(500 * time.Millisecond)
		updater.Restart()
	}()
}

func updateAutoHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}
	if err := config.SetAutoUpdate(req.Enabled); err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to save the config", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]bool{"autoUpdate": req.Enabled})
}

// Require an explicit string: missing and null must not count as a blank password.
func readPassword(w http.ResponseWriter, r *http.Request) *string {
	var req struct {
		Password *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Expected a password string", "")
		return nil
	}
	return req.Password
}

func passwordHandler(w http.ResponseWriter, r *http.Request) {
	if !config.PasswordEnabled() {
		helpers.WriteErrorResponse(w, http.StatusConflict, "Temporary sessions have no password", "")
		return
	}
	password := readPassword(w, r)
	if password == nil {
		return
	}
	if len(*password) > 72 {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Password exceeds 72 bytes", "")
		return
	}
	if err := config.SetPassword(*password); err != nil {
		helpers.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to save password", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func authHandler(w http.ResponseWriter, r *http.Request) {
	password := readPassword(w, r)
	if password == nil {
		return
	}
	sessionId := auth.Authenticate(*password)
	if sessionId == "" {
		helpers.WriteErrorResponse(w, http.StatusUnauthorized, "Authentication failed", "")
		return
	}

	setSessionCookie(w, sessionId)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Authentication successful",
	})
}

func apiMiddleware(next middleware.RequestHandler, limiter *middleware.Limiter, unauthenticated bool) middleware.RequestHandler {
	headers := http.Header{
		"Content-Type": []string{"application/json"},
	}
	next = middleware.HeadersMiddleware(next, headers)
	if !unauthenticated {
		next = middleware.AuthMiddleware(next)
	}

	return middleware.PerformanceMiddleware(
		limiter.Middleware(
			middleware.GzipMiddleware(
				next,
			),
		),
	)
}

// transferMiddleware is apiMiddleware for file transfers: authentication and rate limiting only.
func transferMiddleware(next middleware.RequestHandler, limiter *middleware.Limiter) middleware.RequestHandler {
	return limiter.Middleware(middleware.AuthMiddleware(next))
}

func filesListHandler(w http.ResponseWriter, r *http.Request) {
	listing, err := files.List(r.URL.Query().Get("path"))
	if err != nil {
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Failed to list the directory", err.Error())
		return
	}
	json.NewEncoder(w).Encode(listing)
}

func filesDownloadHandler(w http.ResponseWriter, r *http.Request) {
	if err := files.Download(w, r, r.URL.Query().Get("path")); err != nil {
		w.Header().Set("Content-Type", "application/json")
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Failed to download", err.Error())
	}
}

func filesUploadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	query := r.URL.Query()
	saved, err := files.Upload(r, query.Get("path"), query.Get("overwrite") == "1")
	if err != nil {
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Upload failed", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string][]string{"saved": saved})
}

// filesPreviewHandler sends an image to be shown in the page, see files.Preview.
func filesPreviewHandler(w http.ResponseWriter, r *http.Request) {
	if err := files.Preview(w, r, r.URL.Query().Get("path")); err != nil {
		w.Header().Set("Content-Type", "application/json")
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Failed to preview", err.Error())
	}
}

// filesUsageHandler measures the disk usage of a directory and of each subdirectory, like du -x -d 1.
// The walk stops when the client cancels the request.
func filesUsageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	report, err := files.DiskUsage(r.Context(), r.URL.Query().Get("path"))
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Failed to measure the directory", err.Error())
		return
	}
	json.NewEncoder(w).Encode(report)
}

// filesDeleteHandler deletes files and directories. Every path is tried, the errors of all
// failed ones are reported together.
func filesDeleteHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Paths []string `json:"paths"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}
	if err := files.Delete(req.Paths); err != nil {
		helpers.WriteErrorResponse(w, files.HTTPStatus(err), "Failed to delete", err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

// tokenAuthHandler logs in with the one-time token of session mode and opens the panel.
func tokenAuthHandler(w http.ResponseWriter, r *http.Request) {
	sessionId := auth.AuthenticateToken(r.URL.Query().Get("token"))
	if sessionId == "" {
		http.Error(w, "This login link is invalid or was already used. Start a new session.", http.StatusUnauthorized)
		return
	}
	setSessionCookie(w, sessionId)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func setSessionCookie(w http.ResponseWriter, sessionId string) {
	// Older versions set the cookie without a path, so browsers stored it for /api.
	// It would be sent along with the new one, so it's deleted.
	http.SetCookie(w, &http.Cookie{Name: "sessionId", Path: "/api", MaxAge: -1})
	http.SetCookie(w, &http.Cookie{
		Name:  "sessionId",
		Value: sessionId,
		// Without a path, the cookie would only be sent to the directory of the login URL
		Path:     "/",
		MaxAge:   auth.SessionMaxAge,
		HttpOnly: true,
		// Not sent with requests from other sites: a page elsewhere can't use the session to post
		// forms to the panel (uploads, killing processes...)
		SameSite: http.SameSiteStrictMode,
	})
}
