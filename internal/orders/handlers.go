package orders

import (
	"log/slog"
	"net/http"

	"github.com/akashdeepnandi/go-ecommerce/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var params createOrderParams
	if err := json.Read(r, &params); err != nil {
		slog.Error("User sent bad request")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), params)
	if err != nil {
		slog.Error("Internal sent bad request", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, createdOrder)
}
