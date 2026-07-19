package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrCouponNotFound       = errors.NotFound("COUPON_NOT_FOUND", "coupon not found")
	ErrCouponExpired        = errors.BadRequest("COUPON_EXPIRED", "coupon expired")
	ErrCouponOutOfStock     = errors.BadRequest("COUPON_OUT_OF_STOCK", "coupon out of stock")
	ErrCouponLimitReached   = errors.BadRequest("COUPON_LIMIT_REACHED", "coupon per-user limit reached")
	ErrCouponAlreadyUsed    = errors.BadRequest("COUPON_ALREADY_USED", "coupon already used")
	ErrCouponInvalidArgument = errors.BadRequest("COUPON_INVALID_ARGUMENT", "invalid argument")
)

// ============ enums ============

type CouponType int32

const (
	CouponTypeNewUser    CouponType = 1
	CouponTypeActivity   CouponType = 2
	CouponTypeFullReduce CouponType = 3
	CouponTypeDiscount   CouponType = 4
)

type CouponStatus int32

const (
	CouponStatusAvailable CouponStatus = 1
	CouponStatusUsed      CouponStatus = 2
	CouponStatusExpired   CouponStatus = 3
)

// ============ domain models ============

type Coupon struct {
	ID           int64
	Name         string
	Type         CouponType
	Amount       int64
	MinAmount    int64
	GoodsID      int64
	Total        int32
	Received     int32
	ExpireDays   int64
	PerUserLimit int32
	StartTime    string
	EndTime      string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserCoupon struct {
	ID         int64
	UserID     int64
	CouponID   int64
	CouponName string
	Amount     int64
	MinAmount  int64
	GoodsID    int64
	Status     CouponStatus
	OrderID    int64
	UsedAt     *time.Time
	ExpireAt   time.Time
	CreatedAt  time.Time
}

// ============ repo interfaces ============

type CouponRepo interface {
	Create(ctx context.Context, c *Coupon) (*Coupon, error)
	Update(ctx context.Context, c *Coupon) (*Coupon, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*Coupon, error)
	FindActiveByType(ctx context.Context, couponType CouponType) ([]*Coupon, error)
	List(ctx context.Context, filter *CouponListFilter) ([]*Coupon, int32, error)
	IncrReceived(ctx context.Context, id int64) error
}

type UserCouponRepo interface {
	Create(ctx context.Context, uc *UserCoupon) (*UserCoupon, error)
	FindByID(ctx context.Context, id int64) (*UserCoupon, error)
	CountByUserAndCoupon(ctx context.Context, userID, couponID int64) (int32, error)
	UpdateStatus(ctx context.Context, id int64, status CouponStatus, orderID int64) error
	List(ctx context.Context, filter *UserCouponListFilter) ([]*UserCoupon, int32, error)
	CountAvailable(ctx context.Context, userID int64) (int32, error)
}

type CouponListFilter struct {
	Type     CouponType
	GoodsID  int64
	Page     int32
	PageSize int32
}

type UserCouponListFilter struct {
	UserID   int64
	Status   CouponStatus
	Page     int32
	PageSize int32
}

// ============ usecase ============

type CouponUsecase struct {
	couponRepo     CouponRepo
	userCouponRepo UserCouponRepo
}

func NewCouponUsecase(couponRepo CouponRepo, userCouponRepo UserCouponRepo) *CouponUsecase {
	return &CouponUsecase{couponRepo: couponRepo, userCouponRepo: userCouponRepo}
}

// ============ template management ============

func (uc *CouponUsecase) CreateCoupon(ctx context.Context, c *Coupon) (*Coupon, error) {
	if c.Name == "" || c.Amount <= 0 {
		return nil, ErrCouponInvalidArgument
	}
	return uc.couponRepo.Create(ctx, c)
}

func (uc *CouponUsecase) UpdateCoupon(ctx context.Context, c *Coupon) (*Coupon, error) {
	if c.ID <= 0 {
		return nil, ErrCouponInvalidArgument
	}
	return uc.couponRepo.Update(ctx, c)
}

func (uc *CouponUsecase) DeleteCoupon(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}
	return uc.couponRepo.Delete(ctx, id)
}

func (uc *CouponUsecase) GetCoupon(ctx context.Context, id int64) (*Coupon, error) {
	return uc.couponRepo.FindByID(ctx, id)
}

func (uc *CouponUsecase) ListCoupons(ctx context.Context, filter *CouponListFilter) ([]*Coupon, int32, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}
	return uc.couponRepo.List(ctx, filter)
}

// ============ user coupon ============

func (uc *CouponUsecase) Receive(ctx context.Context, userID, couponID int64) (*UserCoupon, error) {
	coupon, err := uc.couponRepo.FindByID(ctx, couponID)
	if err != nil {
		return nil, ErrCouponNotFound
	}

	// Check stock
	if coupon.Received >= coupon.Total {
		return nil, ErrCouponOutOfStock
	}

	// Check per-user limit
	if coupon.PerUserLimit > 0 {
		count, _ := uc.userCouponRepo.CountByUserAndCoupon(ctx, userID, couponID)
		if count >= coupon.PerUserLimit {
			return nil, ErrCouponLimitReached
		}
	}

	// Calculate expire time
	expireAt := time.Now().Add(time.Duration(coupon.ExpireDays) * 24 * time.Hour)

	uc2, err := uc.userCouponRepo.Create(ctx, &UserCoupon{
		UserID:     userID,
		CouponID:   couponID,
		CouponName: coupon.Name,
		Amount:     coupon.Amount,
		MinAmount:  coupon.MinAmount,
		GoodsID:    coupon.GoodsID,
		Status:     CouponStatusAvailable,
		ExpireAt:   expireAt,
	})
	if err != nil {
		return nil, err
	}

	// Increment received count
	_ = uc.couponRepo.IncrReceived(ctx, couponID)

	return uc2, nil
}

func (uc *CouponUsecase) Use(ctx context.Context, id int64, orderID int64) error {
	uc2, err := uc.userCouponRepo.FindByID(ctx, id)
	if err != nil {
		return ErrCouponNotFound
	}
	if uc2.Status == CouponStatusUsed {
		return ErrCouponAlreadyUsed
	}
	if uc2.Status == CouponStatusExpired {
		return ErrCouponExpired
	}
	if time.Now().After(uc2.ExpireAt) {
		_ = uc.userCouponRepo.UpdateStatus(ctx, id, CouponStatusExpired, 0)
		return ErrCouponExpired
	}
	return uc.userCouponRepo.UpdateStatus(ctx, id, CouponStatusUsed, orderID)
}

func (uc *CouponUsecase) ListUserCoupons(ctx context.Context, filter *UserCouponListFilter) ([]*UserCoupon, int32, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}
	return uc.userCouponRepo.List(ctx, filter)
}

func (uc *CouponUsecase) CountAvailable(ctx context.Context, userID int64) (int32, error) {
	return uc.userCouponRepo.CountAvailable(ctx, userID)
}

// AutoIssueNewUserCoupons finds all active NEW_USER type coupons and issues them to the user.
// Called by Kafka consumer when a new user registers.
func (uc *CouponUsecase) AutoIssueNewUserCoupons(ctx context.Context, userID int64) error {
	coupons, err := uc.couponRepo.FindActiveByType(ctx, CouponTypeNewUser)
	if err != nil {
		return err
	}

	issued := 0
	for _, coupon := range coupons {
		// Skip if out of stock
		if coupon.Received >= coupon.Total {
			continue
		}
		// Skip if user already claimed (per_user_limit check)
		if coupon.PerUserLimit > 0 {
			count, _ := uc.userCouponRepo.CountByUserAndCoupon(ctx, userID, coupon.ID)
			if count >= coupon.PerUserLimit {
				continue
			}
		}

		expireAt := time.Now().Add(time.Duration(coupon.ExpireDays) * 24 * time.Hour)
		_, err := uc.userCouponRepo.Create(ctx, &UserCoupon{
			UserID:     userID,
			CouponID:   coupon.ID,
			CouponName: coupon.Name,
			Amount:     coupon.Amount,
			MinAmount:  coupon.MinAmount,
			GoodsID:    coupon.GoodsID,
			Status:     CouponStatusAvailable,
			ExpireAt:   expireAt,
		})
		if err != nil {
			continue // skip failures, don't block others
		}
		_ = uc.couponRepo.IncrReceived(ctx, coupon.ID)
		issued++
	}

	return nil
}
