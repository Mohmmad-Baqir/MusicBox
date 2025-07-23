package utility

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details"`
}
type SuccessfullyDownloadResponse struct {
	Path  string `json:"path"`
	Name  string `json:name`
	Type  string `json:"type"`
	Count int    `json:"num_of_songs"`
}

func RespondWithError(w http.ResponseWriter, code int, errMsg string, details ...string) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	resp := ErrorResponse{
		Error: errMsg,
	}

	// https://youtube.com/playlist?list=PL-QvSRz8uhNGYmSIKDF57Ak5SAXQ6TKvl&si=1QAiKKgEIPTCSCXh
	if len(details) > 0 {
		resp.Details = details[0]
	}
	json.NewEncoder(w).Encode(resp)
}

func NewSuccessfullyDownloadResponse(path, name, style string, count int) SuccessfullyDownloadResponse {
	return SuccessfullyDownloadResponse{path, name, style, count}
}
