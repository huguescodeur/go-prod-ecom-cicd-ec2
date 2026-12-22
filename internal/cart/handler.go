package cart

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

type createCartItemDTO struct {
	ProductID int64 `json:"productID"`
	Quantity  int   `json:"quantity"`
}

type updateCartItemDTO struct {
	ItemID   int64 `json:"itemID"`
	Quantity int   `json:"quantity"`
}

func (h *Handler) HandlerItemsCart(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:

		detailsCart, err := h.service.GetDetailsCartByUserID(r.Context(), int64(id))
		if err != nil {
			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"total": len(detailsCart),
			"data":  detailsCart,
		}); err != nil {
			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		var req createCartItemDTO
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		createdItem, err := h.service.AddItemCart(r.Context(), int64(id), req.ProductID, req.Quantity)
		if err != nil {
			if errors.Is(err, ErrorProductID) {
				http.Error(w, "invalid or missing product id", http.StatusBadRequest)
				return
			}

			if errors.Is(err, ErrQuantity) {
				http.Error(w, "quantity must greater than 0", http.StatusBadRequest)
				return
			}

			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(createdItem); err != nil {
			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}

	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) HandlerItemsByID(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	itemIDStr := r.PathValue("item_id")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		var req updateCartItemDTO
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		updatedItem, err := h.service.UpdateItemCart(r.Context(), req.Quantity, int64(itemID), int64(userID))
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.Error(w, "item not found", http.StatusNotFound)
				return
			}

			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}

	case http.MethodDelete:
		err := h.service.DeleteItemCart(r.Context(), int64(itemID), int64(userID))
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.Error(w, "item does not exist", http.StatusNotFound)
				return
			}

			log.Printf("error server: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		w.Header().Set("Allow", "PATCH, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
