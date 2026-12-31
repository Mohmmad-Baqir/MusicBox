package api

import (
	"MusicBox/internal/jobs"
	"MusicBox/internal/progress"
	"MusicBox/internal/session"
	"MusicBox/internal/utility"
	"context"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type JobHandler struct {
	Jobs *jobs.Manager
}

func (h JobHandler) Start(w http.ResponseWriter, r *http.Request) {
	info, dirPath, ok := parseDownload(w, r)
	if !ok {
		return
	}
	job := h.Jobs.Start(dirPath, func(ctx context.Context, report progress.Reporter) error {
		_, err := download(ctx, info, dirPath, report)
		return err
	})
	w.Header().Set("Location", "/jobs/"+job.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(job)
}

func (h JobHandler) Get(w http.ResponseWriter, r *http.Request) {
	folder, _ := session.Folder(r)
	job, ok := h.Jobs.Get(folder, mux.Vars(r)["id"])
	if !ok {
		utility.RespondWithError(w, http.StatusNotFound, "Job not found")
		return
	}
	// Polling keeps the session alive for downloads that outlast the cookie.
	session.Refresh(w, r)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

func (h JobHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	folder, _ := session.Folder(r)
	if !h.Jobs.Cancel(folder, mux.Vars(r)["id"]) {
		utility.RespondWithError(w, http.StatusNotFound, "Job not found")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
