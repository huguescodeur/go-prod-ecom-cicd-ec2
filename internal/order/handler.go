package order

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/huguescodeur/ecom/internal/cart"
	"github.com/huguescodeur/ecom/internal/product"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) HandlerCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	order, err := h.service.Checkout(r.Context(), int64(id))
	if err != nil {
		if errors.Is(err, ErrInvalidQuantity) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		if errors.Is(err, cart.ErrNotFound) {
			http.Error(w, "not data", http.StatusNotFound)
			return
		}

		var stockErr *product.ErrInsufficientStock

		if errors.As(err, &stockErr) {
			http.Error(w, stockErr.Error(), http.StatusBadRequest)
			return
		}

		log.Printf("error server: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(order); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

}
