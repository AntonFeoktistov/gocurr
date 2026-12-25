package handlers

import (
	"encoding/json"
	"gocurr/service"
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
		WriteError(w, err)
		return
	}

	data, err := json.Marshal(convertResponse)
	if err != nil {
		WriteError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, data)

}
