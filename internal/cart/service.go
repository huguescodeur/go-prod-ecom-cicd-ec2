package cart

import (
	"context"
	"errors"
)

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) GetDetailsCartByUserID(ctx context.Context, userID int64) ([]*CartItemDetail, error) {
	return s.repo.GetDetailsByUserID(ctx, userID)
}

func (s *Service) AddItemCart(ctx context.Context, userID, productID int64, quantity int) (*CartItem, error) {
	if productID == 0 {
		return nil, ErrorProductID
	}

	if quantity <= 0 {
		return nil, ErrQuantity
	}
	c, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return nil, err
		}

		c, err = s.repo.Add(ctx, &Cart{UserID: userID})
		if err != nil {
			return nil, err
		}

	}

	cartItem := &CartItem{
		CartID:    c.ID,
		ProductID: productID,
		Quantity:  quantity,
	}

	return s.repo.AddItem(ctx, cartItem)
}

func (s *Service) UpdateItemCart(ctx context.Context, quantity int, itemID, userID int64) (int, error) {
	if quantity <= 0 {
		return 0, s.repo.DeleteItem(ctx, itemID, userID)
	}

	return s.repo.UpdateItem(ctx, quantity, itemID, userID)
}

func (s *Service) DeleteItemCart(ctx context.Context, itemID, userID int64) error {
	return s.repo.DeleteItem(ctx, itemID, userID)
}
