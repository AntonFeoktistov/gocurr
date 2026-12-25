package handlers

import (
	"encoding/json"
	"gocurr/service"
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
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(exRates)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)
}

func (h *ExchangeHandler) GetByCodes(w http.ResponseWriter, r *http.Request) {
	codes := r.PathValue("codes")

	exRate, err := h.service.GetByCodes(codes)
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(exRate)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)
}

func (h *ExchangeHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		WriteError(w, err)
		return
	}

	baseCurrencyCode := r.FormValue("baseCurrencyCode")
	targetCurrencyCode := r.FormValue("targetCurrencyCode")
	rate := r.FormValue("rate")

	exchangeRate, err := h.service.Create(baseCurrencyCode, targetCurrencyCode, rate)
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(exchangeRate)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusCreated, data)
}

func (h *ExchangeHandler) Update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		WriteError(w, err)
		return
	}

	codes := r.PathValue("codes")
	rate := r.FormValue("rate")

	exchangeRate, err := h.service.Update(codes, rate)
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(exchangeRate)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)
}
