package product

import (
	"context"
	"strings"
)

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) CreateProduct(ctx context.Context, p *Product) (*Product, error) {
	if len(strings.TrimSpace(p.Name)) == 0 {
		return nil, ErrProductNameRequired
	}

	if p.Price <= 0 {
		return nil, ErrProductPriceInvalid
	}

	if p.Stock < 0 {
		return nil, ErrProductStockInvalid
	}

	return s.repo.Create(ctx, p)
}

func (s *Service) GetProductByID(ctx context.Context, id int) (*Product, error) {
	return s.repo.GetByID(ctx, id)
}
