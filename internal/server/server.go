package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
)

func NewHandler(
	logger *slog.Logger,
	jobStore *JobStore,
	runner *Runner,
	dataDir string,
) http.Handler {

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", handleHealthz())
	mux.Handle("POST /upload", handleUpload(logger, jobStore, runner, dataDir))
	mux.Handle("GET /jobs/{id}", handleStatus(logger, jobStore))
	mux.Handle("GET /jobs/{id}/out", handleDownload(logger, jobStore, dataDir))
	mux.Handle("GET /jobs/{id}/hls/", handleHLS(logger, jobStore, dataDir))

	return mux
}

func handleHLS(logger *slog.Logger, jobStore *JobStore, dataDir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		logger.Info("serving HLS", "id", id, "path", filepath.Join(dataDir, id, "output", "hls"))

		job, has := jobStore.GetByID(JobID(id))
		if !has {
			http.NotFound(w, r)
			return
		}

		if job.State != StateDone {
			http.Error(w, "job not finished", http.StatusConflict)
			return
		}
		fs := http.FileServer(http.Dir(filepath.Join(dataDir, id, "output", "hls")))

		prefix := fmt.Sprintf("/jobs/%s/hls/", id)
		logger.Info("strip", "urlPath", r.URL.Path, "prefix", prefix, "hasPrefix", strings.HasPrefix(r.URL.Path, prefix))
		http.StripPrefix(prefix, fs).ServeHTTP(w, r)

	})
}
