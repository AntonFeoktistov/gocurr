package handlers

import (
	"encoding/json"
	"errors"
	"gocurr/curr_errors"
	"gocurr/service"
	"log/slog"
	"net/http"
)

type ConvertHandler struct {
	service *service.ConvertService
}

func NewConvertHandler(service *service.ConvertService) *ConvertHandler {
	return &ConvertHandler{service: service}
}

func (h *ConvertHandler) Convert(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	amount := r.URL.Query().Get("amount")

	convertResponse, err := h.service.Convert(from, to, amount)

	if err != nil {
		codes := from + to
		var notValid *curr_errors.NotValidError
		var notFound *curr_errors.NotFoundError

		switch {
		case errors.As(err, &notValid):
			slog.Warn("Invalid currency codes", "codes", codes)
			WriteJSONError(w, http.StatusBadRequest, "Некорректный код валюты")
			return

		case errors.As(err, &notFound):
			slog.Warn("Exchange rate not found", "codes", codes)
			WriteJSONError(w, http.StatusNotFound, "Обменный курс не найден")
			return

		default:
			slog.Error("Unexpected error in GetByCodes", "codes", codes, "err", err)
			WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			return
		}
	}

	data, err := json.Marshal(convertResponse)
	if err != nil {
		slog.Error("JSON marshal error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Encoding error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Error("write response error", "err", err)
	}
}
