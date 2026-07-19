package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrCartNotFound       = errors.NotFound("CART_NOT_FOUND", "cart item not found")
	ErrCartInvalidArgument = errors.BadRequest("CART_INVALID_ARGUMENT", "invalid argument")
)

// ============ domain model ============

type CartItem struct {
	ID         int64
	UserID     int64
	GoodsID    int64
	GoodsName  string
	GoodsImage string
	SkuID      int64
	Count      int32
	Price      int64
	Selected   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ============ repo interface ============

type CartRepo interface {
	AddItem(ctx context.Context, item *CartItem) (*CartItem, error)
	FindByUserAndGoods(ctx context.Context, userID, goodsID, skuID int64) (*CartItem, error)
	UpdateItem(ctx context.Context, id int64, count int32, selected bool) error
	DeleteItem(ctx context.Context, id int64) error
	FindByUserID(ctx context.Context, userID int64) ([]*CartItem, error)
	SelectAll(ctx context.Context, userID int64, selected bool) error
	DeleteSelected(ctx context.Context, userID int64) (int32, error)
}

// ============ usecase ============

type CartUsecase struct {
	repo CartRepo
}

func NewCartUsecase(repo CartRepo) *CartUsecase {
	return &CartUsecase{repo: repo}
}

// AddItem adds a goods item to the cart. If the same goods+sku already exists,
// increment count instead of creating a duplicate row.
func (uc *CartUsecase) AddItem(ctx context.Context, item *CartItem) (*CartItem, error) {
	if item.GoodsID <= 0 || item.Count <= 0 {
		return nil, ErrCartInvalidArgument
	}

	existing, err := uc.repo.FindByUserAndGoods(ctx, item.UserID, item.GoodsID, item.SkuID)
	if err == nil && existing != nil {
		// already in cart — increment count
		if err := uc.repo.UpdateItem(ctx, existing.ID, existing.Count+item.Count, true); err != nil {
			return nil, err
		}
		existing.Count += item.Count
		return existing, nil
	}

	return uc.repo.AddItem(ctx, item)
}

// UpdateItem updates count and/or selected status.
func (uc *CartUsecase) UpdateItem(ctx context.Context, id int64, count int32, selected bool) error {
	if id <= 0 || count <= 0 {
		return ErrCartInvalidArgument
	}
	return uc.repo.UpdateItem(ctx, id, count, selected)
}

// DeleteItem removes an item from the cart.
func (uc *CartUsecase) DeleteItem(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}
	return uc.repo.DeleteItem(ctx, id)
}

// GetCart returns all cart items for a user along with summary statistics.
func (uc *CartUsecase) GetCart(ctx context.Context, userID int64) ([]*CartItem, int32, int32, int64, error) {
	items, err := uc.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	var selectedCount int32
	var totalPrice int64
	for _, item := range items {
		if item.Selected {
			selectedCount++
			totalPrice += int64(item.Count) * item.Price
		}
	}
	return items, int32(len(items)), selectedCount, totalPrice, nil
}

// SelectAll selects or deselects all items for a user.
func (uc *CartUsecase) SelectAll(ctx context.Context, userID int64, selected bool) error {
	return uc.repo.SelectAll(ctx, userID, selected)
}

// ClearSelected deletes all selected items for a user.
func (uc *CartUsecase) ClearSelected(ctx context.Context, userID int64) (int32, error) {
	if userID <= 0 {
		return 0, ErrCartInvalidArgument
	}
	return uc.repo.DeleteSelected(ctx, userID)
}
