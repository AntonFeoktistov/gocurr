package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"gocurr/currerrors"
)

func WriteJSONError(w http.ResponseWriter, status int, message string) {
	data, err := json.Marshal(map[string]string{"message": message})
	if err != nil {
		slog.Error("marshal error response", "err", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"internal error"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("write response error", "err", err)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	if err == nil {
		slog.Error("WriteError called with nil error")
		WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	var (
		notValid      *currerrors.NotValidError
		notFound      *currerrors.NotFoundError
		currencyExist *currerrors.CurrencyAlreadyExistsError
		rateExist     *currerrors.ExchangeRateAlreadyExistsError
		internal      *currerrors.InternalError
	)

	switch {
	case errors.As(err, &notValid):
		slog.Warn("invalid request data", "err", err)
		WriteJSONError(w, http.StatusBadRequest, "Некорректные данные")

	case errors.As(err, &notFound):
		slog.Warn("resource not found", "err", err)
		WriteJSONError(w, http.StatusNotFound, "Не найдено")

	case errors.As(err, &currencyExist):
		slog.Warn("currency already exists", "err", err)
		WriteJSONError(w, http.StatusConflict, "Валюта уже существует")

	case errors.As(err, &rateExist):
		slog.Warn("exchange rate already exists", "err", err)
		WriteJSONError(w, http.StatusConflict, "Курс уже существует")

	case errors.As(err, &internal):
		slog.Error("internal error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")

	default:
		slog.Error("unexpected error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	}
}
