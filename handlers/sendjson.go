package handlers

import (
	"log/slog"
	"net/http"
)

func SendJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Error("write response error", "err", err)
	}
}
