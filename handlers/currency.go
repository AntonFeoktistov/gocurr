package handlers

import (
	"encoding/json"
	"gocurr/service"
	"net/http"
)

type CurrencyHandler struct {
	service *service.CurrencyService
}

func NewCurrencyHandler(service *service.CurrencyService) *CurrencyHandler {
	return &CurrencyHandler{service: service}
}

func (h *CurrencyHandler) List(w http.ResponseWriter, r *http.Request) {
	currencies, err := h.service.ListCurrencies()
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(currencies)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)
}

func (h *CurrencyHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	currency, err := h.service.GetByCode(code)
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(currency)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)
}

func (h *CurrencyHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		WriteError(w, err)
		return
	}

	name := r.FormValue("name")
	code := r.FormValue("code")
	sign := r.FormValue("sign")

	currency, err := h.service.CreateCurrency(name, code, sign)
	if err != nil {
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(currency)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusCreated, data)
}
