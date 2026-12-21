package handlers

import (
	"encoding/json"
	"errors"
	"gocurr/curr_errors"
	"gocurr/service"
	"log/slog"
	"net/http"
)

type ExchangeHandler struct {
	service *service.ExchangeService
}

func NewExchangeHandler(service *service.ExchangeService) *ExchangeHandler {
	return &ExchangeHandler{service: service}
}

func (h *ExchangeHandler) List(w http.ResponseWriter, r *http.Request) {
	exRates, err := h.service.ListRates()
	if err != nil {
		slog.Error("ListRates error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Problem with getting exchange rates")
		return
	}

	data, err := json.Marshal(exRates)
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

func (h *ExchangeHandler) GetByCodes(w http.ResponseWriter, r *http.Request) {
	codes := r.PathValue("codes")

	exRate, err := h.service.GetByCodes(codes)
	if err != nil {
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

	data, err := json.Marshal(exRate)
	if err != nil {
		slog.Error("JSON marshal error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Ошибка кодирования ответа")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Error("write response error", "err", err)
	}
}

func (h *ExchangeHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.Error("ParseForm error", "err", err)
		WriteJSONError(w, http.StatusBadRequest, "Некорректные данные формы")
		return
	}

	baseCurrencyCode := r.FormValue("baseCurrencyCode")
	targetCurrencyCode := r.FormValue("targetCurrencyCode")
	rate := r.FormValue("rate")

	exchangeRate, err := h.service.Create(baseCurrencyCode, targetCurrencyCode, rate)
	if err != nil {
		var notValid *curr_errors.NotValidError
		var alreadyExists *curr_errors.ExchangeRateAlreadyExistsError
		var notFound *curr_errors.NotFoundError

		switch {
		case errors.As(err, &notValid):
			slog.Warn("Invalid exchange rate data",
				"base", baseCurrencyCode, "target", targetCurrencyCode, "rate", rate)
			WriteJSONError(w, http.StatusBadRequest, "Некорректные данные курса")
			return

		case errors.As(err, &alreadyExists):
			slog.Warn("Exchange rate already exists",
				"base", baseCurrencyCode, "target", targetCurrencyCode)
			WriteJSONError(w, http.StatusConflict, "Курс уже существует")
			return

		case errors.As(err, &notFound):
			slog.Warn("Currency not found", "err", err)
			WriteJSONError(w, http.StatusNotFound, "Валюта не найдена")
			return

		default:
			slog.Error("Unexpected error creating exchange rate", "err", err)
			WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			return
		}
	}

	data, err := json.Marshal(exchangeRate)
	if err != nil {
		slog.Error("JSON marshal error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Encoding error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(data); err != nil {
		slog.Error("write response error", "err", err)
	}
}

func (h *ExchangeHandler) Update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.Error("ParseForm error", "err", err)
		WriteJSONError(w, http.StatusBadRequest, "Некорректные данные формы")
		return
	}

	codes := r.PathValue("codes")
	rate := r.FormValue("rate")

	exchangeRate, err := h.service.Update(codes, rate)
	if err != nil {
		var notValid *curr_errors.NotValidError
		var notFound *curr_errors.NotFoundError

		switch {
		case errors.As(err, &notValid):
			slog.Warn("Invalid exchange rate data", "codes", codes, "rate", rate)
			WriteJSONError(w, http.StatusBadRequest, "Некорректные данные курса")
			return

		case errors.As(err, &notFound):
			slog.Warn("Exchange Rate not found", "err", err)
			WriteJSONError(w, http.StatusNotFound, "Валюта не найдена")
			return

		default:
			slog.Error("Unexpected error creating exchange rate", "err", err)
			WriteJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			return
		}
	}

	data, err := json.Marshal(exchangeRate)
	if err != nil {
		slog.Error("JSON marshal error", "err", err)
		WriteJSONError(w, http.StatusInternalServerError, "Encoding error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(data); err != nil {
		slog.Error("write response error", "err", err)
	}
}
