package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrGoodsNotFound       = errors.NotFound("GOODS_NOT_FOUND", "goods not found")
	ErrCategoryNotFound    = errors.NotFound("CATEGORY_NOT_FOUND", "category not found")
	ErrImageNotFound       = errors.NotFound("IMAGE_NOT_FOUND", "image not found")
	ErrGoodsInvalidArgument = errors.BadRequest("GOODS_INVALID_ARGUMENT", "invalid argument")
)

// GoodsRepo is the repository interface for goods.
type GoodsRepo interface {
	CreateGoods(ctx context.Context, g *Goods) (*Goods, error)
	UpdateGoods(ctx context.Context, g *Goods) (*Goods, error)
	DeleteGoods(ctx context.Context, id int64) error
	FindGoodsByID(ctx context.Context, id int64) (*Goods, error)
	ListGoods(ctx context.Context, categoryID int64, keyword, sort string, page, pageSize int32) ([]*Goods, int32, error)

	CreateImage(ctx context.Context, img *GoodsImage) (*GoodsImage, error)
	DeleteImage(ctx context.Context, id int64) error
	ListImages(ctx context.Context, goodsID int64) ([]*GoodsImage, error)

	CreateCategory(ctx context.Context, c *Category) (*Category, error)
	UpdateCategory(ctx context.Context, c *Category) (*Category, error)
	DeleteCategory(ctx context.Context, id int64) error
	ListCategories(ctx context.Context, parentID int64) ([]*Category, error)
	GetAllCategories(ctx context.Context) ([]*Category, error)
}

// Goods is the goods domain model.
type Goods struct {
	ID          int64
	Name        string
	Price       int64
	CategoryID  int64
	Brand       string
	Stock       int32
	Sale        int32
	Tags        string
	DetailInfo  string
	CoverImage  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GoodsImage is the goods image domain model.
type GoodsImage struct {
	ID        int64
	GoodsID   int64
	URL       string
	Sort      int32
	CreatedAt time.Time
}

// Category is the category domain model.
type Category struct {
	ID       int64
	Name     string
	ParentID int64
	Level    int32
	IconURL  string
	Sort     int32
}

// GoodsUsecase handles goods business logic.
type GoodsUsecase struct {
	repo GoodsRepo
}

// NewGoodsUsecase creates a GoodsUsecase.
func NewGoodsUsecase(repo GoodsRepo) *GoodsUsecase {
	return &GoodsUsecase{repo: repo}
}

// ============ Goods ============

func (uc *GoodsUsecase) CreateGoods(ctx context.Context, g *Goods) (*Goods, error) {
	if g == nil || g.Name == "" {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.CreateGoods(ctx, g)
}

func (uc *GoodsUsecase) UpdateGoods(ctx context.Context, g *Goods) (*Goods, error) {
	if g == nil || g.ID <= 0 {
		return nil, ErrGoodsInvalidArgument
	}
	if _, err := uc.repo.FindGoodsByID(ctx, g.ID); err != nil {
		return nil, ErrGoodsNotFound
	}
	return uc.repo.UpdateGoods(ctx, g)
}

func (uc *GoodsUsecase) DeleteGoods(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}
	return uc.repo.DeleteGoods(ctx, id)
}

func (uc *GoodsUsecase) GetGoods(ctx context.Context, id int64) (*Goods, error) {
	if id <= 0 {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.FindGoodsByID(ctx, id)
}

func (uc *GoodsUsecase) ListGoods(ctx context.Context, categoryID int64, keyword, sort string, page, pageSize int32) ([]*Goods, int32, error) {
	return uc.repo.ListGoods(ctx, categoryID, keyword, sort, page, pageSize)
}

// ============ Image ============

func (uc *GoodsUsecase) CreateImage(ctx context.Context, img *GoodsImage) (*GoodsImage, error) {
	if img == nil || img.GoodsID <= 0 || img.URL == "" {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.CreateImage(ctx, img)
}

func (uc *GoodsUsecase) DeleteImage(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}
	return uc.repo.DeleteImage(ctx, id)
}

func (uc *GoodsUsecase) ListImages(ctx context.Context, goodsID int64) ([]*GoodsImage, error) {
	if goodsID <= 0 {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.ListImages(ctx, goodsID)
}

// ============ Category ============

func (uc *GoodsUsecase) CreateCategory(ctx context.Context, c *Category) (*Category, error) {
	if c == nil || c.Name == "" {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.CreateCategory(ctx, c)
}

func (uc *GoodsUsecase) UpdateCategory(ctx context.Context, c *Category) (*Category, error) {
	if c == nil || c.ID <= 0 {
		return nil, ErrGoodsInvalidArgument
	}
	return uc.repo.UpdateCategory(ctx, c)
}

func (uc *GoodsUsecase) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}
	return uc.repo.DeleteCategory(ctx, id)
}

func (uc *GoodsUsecase) ListCategories(ctx context.Context, parentID int64) ([]*Category, error) {
	return uc.repo.ListCategories(ctx, parentID)
}

func (uc *GoodsUsecase) GetAllCategories(ctx context.Context) ([]*Category, error) {
	return uc.repo.GetAllCategories(ctx)
}
