package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/aftersale/biz"
)

var ProviderSet = wire.NewSet(NewData, NewRefundRepo, wire.Bind(new(biz.RefundRepo), new(*refundRepo)))

type Data struct{ db *gorm.DB }

func (d *Data) DB(ctx context.Context) *gorm.DB { return d.db.WithContext(ctx) }

func NewData(logger *slog.Logger) (*Data, func(), error) {
	db, _ := gorm.Open(mysql.Open("root:root@tcp(43.142.57.35:13316)/shop_aftersale?parseTime=True&loc=Local"), &gorm.Config{})
	d := &Data{db: db}
	return d, func() { sqlDB, _ := d.db.DB(); sqlDB.Close() }, nil
}

type refundPO struct {
	ID             int64  `gorm:"primaryKey;autoIncrement"`
	OrderID        int64  `gorm:"column:order_id;index;not null"`
	UserID         int64  `gorm:"column:user_id;index;not null"`
	GoodsID        int64  `gorm:"column:goods_id;default:0"`
	Reason         string `gorm:"column:reason;type:varchar(500)"`
	Amount         int64  `gorm:"column:amount;not null"`
	Status         int32  `gorm:"column:status;default:0"`
	RejectReason   string `gorm:"column:reject_reason;type:varchar(500)"`
	ReturnTracking string `gorm:"column:return_tracking;type:varchar(100)"`
	ReturnCarrier  string `gorm:"column:return_carrier;type:varchar(50)"`
	CreatedAt      int64  `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt      int64  `gorm:"column:updated_at;autoUpdateTime:milli"`
	ApprovedAt     *int64 `gorm:"column:approved_at"`
	ReturnedAt     *int64 `gorm:"column:returned_at"`
	CompletedAt    *int64 `gorm:"column:completed_at"`
}

func (refundPO) TableName() string { return "order_refunds" }

func (po *refundPO) toBiz() *biz.Refund {
	r := &biz.Refund{
		ID: po.ID, OrderID: po.OrderID, UserID: po.UserID, GoodsID: po.GoodsID,
		Reason: po.Reason, Amount: po.Amount, Status: biz.RefundStatus(po.Status),
		RejectReason: po.RejectReason, ReturnTracking: po.ReturnTracking, ReturnCarrier: po.ReturnCarrier,
		CreatedAt: time.UnixMilli(po.CreatedAt), UpdatedAt: time.UnixMilli(po.UpdatedAt),
	}
	if po.ApprovedAt != nil { t := time.UnixMilli(*po.ApprovedAt); r.ApprovedAt = &t }
	if po.ReturnedAt != nil { t := time.UnixMilli(*po.ReturnedAt); r.ReturnedAt = &t }
	if po.CompletedAt != nil { t := time.UnixMilli(*po.CompletedAt); r.CompletedAt = &t }
	return r
}

type refundRepo struct{ data *Data }

func NewRefundRepo(data *Data) *refundRepo { return &refundRepo{data: data} }

func (r *refundRepo) Create(ctx context.Context, ref *biz.Refund) (*biz.Refund, error) {
	po := &refundPO{OrderID: ref.OrderID, UserID: ref.UserID, GoodsID: ref.GoodsID, Reason: ref.Reason, Amount: ref.Amount, Status: int32(ref.Status)}
	if err := r.data.DB(ctx).Create(po).Error; err != nil { return nil, err }
	return po.toBiz(), nil
}
func (r *refundRepo) FindByID(ctx context.Context, id int64) (*biz.Refund, error) {
	var po refundPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil { return nil, err }
	return po.toBiz(), nil
}
func (r *refundRepo) UpdateStatus(ctx context.Context, id int64, status biz.RefundStatus, extra map[string]interface{}) error {
	updates := map[string]interface{}{"status": int32(status)}
	now := time.Now().UnixMilli()
	switch status {
	case biz.StatusApproved: updates["approved_at"] = now
	case biz.StatusReturned: updates["returned_at"] = now
	case biz.StatusCompleted: updates["completed_at"] = now
	}
	for k, v := range extra { updates[k] = v }
	return r.data.DB(ctx).Model(&refundPO{}).Where("id = ?", id).Updates(updates).Error
}
func (r *refundRepo) List(ctx context.Context, f *biz.RefundFilter) ([]*biz.Refund, int32, error) {
	q := r.data.DB(ctx).Model(&refundPO{})
	if f.UserID > 0 { q = q.Where("user_id = ?", f.UserID) }
	if f.OrderID > 0 { q = q.Where("order_id = ?", f.OrderID) }
	if f.Status > 0 { q = q.Where("status = ?", int32(f.Status)) }
	var total int64; q.Count(&total)
	var pos []refundPO
	q.Order("created_at DESC").Limit(int(f.PageSize)).Offset(int((f.Page-1)*f.PageSize)).Find(&pos)
	items := make([]*biz.Refund, len(pos))
	for i := range pos { items[i] = pos[i].toBiz() }
	return items, int32(total), nil
}
