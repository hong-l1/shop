package biz

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrOrderNotFound       = errors.NotFound("ORDER_NOT_FOUND", "order not found")
	ErrOrderInvalidStatus  = errors.BadRequest("ORDER_INVALID_STATUS", "order status not allowed")
	ErrOrderInvalidArgument = errors.BadRequest("ORDER_INVALID_ARGUMENT", "invalid argument")
)

type OrderStatus int32
const (
	OrderStatusPending   OrderStatus = 1; OrderStatusPaid    OrderStatus = 2
	OrderStatusShipped   OrderStatus = 3; OrderStatusReceived OrderStatus = 4
	OrderStatusCompleted OrderStatus = 5; OrderStatusCancelled OrderStatus = 6
)
type PayType int32
const (PayTypeWechat PayType = 1; PayTypeAlipay PayType = 2; PayTypeUnionpay PayType = 3)

type Order struct {
	ID int64; Number string; UserID int64; Price int64; CouponPrice int64; ActualPrice int64
	PayType PayType; PayNumber string; Status OrderStatus; UserCouponID int64
	TrackingNo string; Carrier string
	ConsigneeName string; ConsigneePhone string; ConsigneeAddress string; Remark string
	CreatedAt time.Time; UpdatedAt time.Time
	PaidAt *time.Time; ShippedAt *time.Time; ReceivedAt *time.Time
}

type OrderGoods struct {
	ID int64; OrderID int64; GoodsID int64; GoodsName string; GoodsImage string
	SkuID int64; Count int32; Price int64; CouponPrice int64; ActualPrice int64; Remark string
}

type OrderRepo interface {
	Create(ctx context.Context, o *Order) (*Order, error)
	CreateGoods(ctx context.Context, g []*OrderGoods) error
	UpdateStatus(ctx context.Context, id int64, s OrderStatus) error
	UpdatePayStatus(ctx context.Context, id int64, s OrderStatus, pn string) error
	ShipOrder(ctx context.Context, id int64, trackingNo, carrier string) error
	ReceiveOrder(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*Order, error)
	FindByNumber(ctx context.Context, n string) (*Order, error)
	FindGoodsByOrderID(ctx context.Context, id int64) ([]*OrderGoods, error)
	List(ctx context.Context, f *OrderListFilter) ([]*Order, int32, error)
}

type OrderListFilter struct {
	UserID int64; Number string; PayType PayType; Status OrderStatus; ConsigneePhone string
	PriceMin int64; PriceMax int64; CreatedAtStart *time.Time; CreatedAtEnd *time.Time
	Page int32; PageSize int32
}

type OrderUsecase struct { repo OrderRepo; clients *GRPCClients }
func NewOrderUsecase(repo OrderRepo, clients *GRPCClients) *OrderUsecase {
	return &OrderUsecase{repo: repo, clients: clients}
}

func (uc *OrderUsecase) CreateOrder(ctx context.Context, o *Order, items []*OrderGoodsItem) (*Order, error) {
	if o == nil || len(items) == 0 { return nil, ErrOrderInvalidArgument }
	if o.ConsigneeName == "" || o.ConsigneePhone == "" || o.ConsigneeAddress == "" { return nil, ErrOrderInvalidArgument }
	o.Status = OrderStatusPending; o.Number = generateOrderNumber()
	for _, item := range items {
		if err := DeductStockGRPC(ctx, uc.clients, item.GoodsID, item.Count); err != nil { return nil, err }
	}
	order, err := uc.repo.Create(ctx, o)
	if err != nil { return nil, err }
	goods := make([]*OrderGoods, len(items))
	for i, item := range items {
		goods[i] = &OrderGoods{OrderID: order.ID, GoodsID: item.GoodsID, GoodsName: item.GoodsName, GoodsImage: item.GoodsImage, SkuID: item.SkuID, Count: item.Count, Price: item.Price, CouponPrice: item.CouponPrice, ActualPrice: item.ActualPrice, Remark: item.Remark}
	}
	if err := uc.repo.CreateGoods(ctx, goods); err != nil { return nil, err }
	_ = ClearUserCartGRPC(ctx, uc.clients, o.UserID)
	return order, nil
}

func (uc *OrderUsecase) GetOrder(ctx context.Context, id int64) (*Order, []*OrderGoods, error) {
	if id <= 0 { return nil, nil, ErrOrderInvalidArgument }
	o, err := uc.repo.FindByID(ctx, id)
	if err != nil { return nil, nil, ErrOrderNotFound }
	g, err := uc.repo.FindGoodsByOrderID(ctx, id)
	return o, g, err
}

func (uc *OrderUsecase) ListOrders(ctx context.Context, f *OrderListFilter) ([]*Order, int32, error) {
	if f.Page <= 0 { f.Page = 1 }; if f.PageSize <= 0 { f.PageSize = 10 }
	return uc.repo.List(ctx, f)
}

func (uc *OrderUsecase) CancelOrder(ctx context.Context, id int64, reason string) error {
	o, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrOrderNotFound }
	if o.Status != OrderStatusPending { return ErrOrderInvalidStatus }
	return uc.repo.UpdateStatus(ctx, id, OrderStatusCancelled)
}

func (uc *OrderUsecase) ShipOrder(ctx context.Context, id int64, trackingNo, carrier string) error {
	o, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrOrderNotFound }
	if o.Status != OrderStatusPaid { return ErrOrderInvalidStatus }
	return uc.repo.ShipOrder(ctx, id, trackingNo, carrier)
}

func (uc *OrderUsecase) ReceiveOrder(ctx context.Context, id int64) error {
	o, err := uc.repo.FindByID(ctx, id)
	if err != nil { return ErrOrderNotFound }
	if o.Status != OrderStatusShipped { return ErrOrderInvalidStatus }
	return uc.repo.ReceiveOrder(ctx, id)
}

func (uc *OrderUsecase) GetOrderByNumber(ctx context.Context, number string) (*Order, error) {
	if number == "" { return nil, ErrOrderInvalidArgument }
	o, err := uc.repo.FindByNumber(ctx, number)
	if err != nil { return nil, ErrOrderNotFound }
	return o, nil
}

func (uc *OrderUsecase) UpdatePayStatus(ctx context.Context, id int64, status OrderStatus, payNumber string) error {
	return uc.repo.UpdatePayStatus(ctx, id, status, payNumber)
}

type OrderGoodsItem struct { GoodsID int64; GoodsName string; GoodsImage string; SkuID int64; Count int32; Price int64; CouponPrice int64; ActualPrice int64; Remark string }

func generateOrderNumber() string {
	now := time.Now()
	return fmt.Sprintf("%s%06d", now.Format("20060102150405"), now.UnixMilli()%1000000)
}
