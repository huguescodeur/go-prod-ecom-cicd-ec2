package product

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

type createRequestDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
}

func (h *Handler) HandlerProduct(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req createRequestDTO

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		p := &Product{
			Name:        req.Name,
			Description: req.Description,
			Price:       req.Price,
			Stock:       req.Stock,
		}

		createdProduct, err := h.service.CreateProduct(r.Context(), p)
		if err != nil {
			switch {
			case errors.Is(err, ErrProductNameRequired):
				http.Error(w, "product name is required", http.StatusBadRequest)
				return

			case errors.Is(err, ErrProductPriceInvalid):
				http.Error(w, "price must be greater than zero", http.StatusBadRequest)
				return

			case errors.Is(err, ErrProductStockInvalid):
				http.Error(w, "stock can be negative", http.StatusBadRequest)
				return

			default:
				log.Printf("create product: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}

			return

		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(createdProduct); err != nil {
			log.Printf("encode created product response: %v", err)
		}

	case http.MethodGet:
		w.Write([]byte("Get All Products"))

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

}

func (h *Handler) HandlerProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid identifiant", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		p, err := h.service.GetProductByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, ErrProductNotFound) {
				http.Error(w, "product not found", http.StatusNotFound)
				return
			}

			log.Printf("get product: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

	}

}
