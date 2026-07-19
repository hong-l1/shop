package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrRefundNotFound = errors.NotFound("REFUND_NOT_FOUND", "refund not found")
	ErrInvalidStatus  = errors.BadRequest("INVALID_STATUS", "invalid refund status")
	ErrInvalidArg     = errors.BadRequest("INVALID_ARG", "invalid argument")
)

type RefundStatus int32

const (
	StatusPending   RefundStatus = 0
	StatusApproved  RefundStatus = 1
	StatusRejected  RefundStatus = 2
	StatusReturned  RefundStatus = 3
	StatusCompleted RefundStatus = 4
)

type Refund struct {
	ID             int64
	OrderID        int64
	UserID         int64
	GoodsID        int64
	Reason         string
	Amount         int64
	Status         RefundStatus
	RejectReason   string
	ReturnTracking string
	ReturnCarrier  string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ApprovedAt     *time.Time
	ReturnedAt     *time.Time
	CompletedAt    *time.Time
}

type RefundRepo interface {
	Create(ctx context.Context, r *Refund) (*Refund, error)
	FindByID(ctx context.Context, id int64) (*Refund, error)
	UpdateStatus(ctx context.Context, id int64, status RefundStatus, extra map[string]interface{}) error
	List(ctx context.Context, f *RefundFilter) ([]*Refund, int32, error)
}

type RefundFilter struct {
	UserID, OrderID int64
	Status          RefundStatus
	Page, PageSize  int32
}

type AftersaleUsecase struct{ repo RefundRepo }

func NewAftersaleUsecase(repo RefundRepo) *AftersaleUsecase { return &AftersaleUsecase{repo: repo} }

func (uc *AftersaleUsecase) CreateRefund(ctx context.Context, r *Refund) (*Refund, error) {
	if r.OrderID <= 0 || r.UserID <= 0 { return nil, ErrInvalidArg }
	r.Status = StatusPending
	return uc.repo.Create(ctx, r)
}

func (uc *AftersaleUsecase) ApproveRefund(ctx context.Context, id int64) error {
	ref, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrRefundNotFound }
	if ref.Status != StatusPending { return ErrInvalidStatus }
	return uc.repo.UpdateStatus(ctx, id, StatusApproved, nil)
}

func (uc *AftersaleUsecase) RejectRefund(ctx context.Context, id int64, reason string) error {
	ref, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrRefundNotFound }
	if ref.Status != StatusPending { return ErrInvalidStatus }
	return uc.repo.UpdateStatus(ctx, id, StatusRejected, map[string]interface{}{"reject_reason": reason})
}

func (uc *AftersaleUsecase) ReturnGoods(ctx context.Context, id int64, tracking, carrier string) error {
	ref, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrRefundNotFound }
	if ref.Status != StatusApproved { return ErrInvalidStatus }
	return uc.repo.UpdateStatus(ctx, id, StatusReturned, map[string]interface{}{
		"return_tracking": tracking, "return_carrier": carrier,
	})
}

func (uc *AftersaleUsecase) CompleteRefund(ctx context.Context, id int64) error {
	ref, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrRefundNotFound }
	if ref.Status != StatusReturned { return ErrInvalidStatus }
	return uc.repo.UpdateStatus(ctx, id, StatusCompleted, nil)
}

func (uc *AftersaleUsecase) GetRefund(ctx context.Context, id int64) (*Refund, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *AftersaleUsecase) ListRefunds(ctx context.Context, f *RefundFilter) ([]*Refund, int32, error) {
	if f.Page <= 0 { f.Page = 1 }
	if f.PageSize <= 0 { f.PageSize = 10 }
	return uc.repo.List(ctx, f)
}
