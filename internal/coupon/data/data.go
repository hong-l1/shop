package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/coupon/biz"
)

var ProviderSet = wire.NewSet(
	NewData,
	NewCouponRepo,
	NewUserCouponRepo,
	wire.Bind(new(biz.CouponRepo), new(*couponRepo)),
	wire.Bind(new(biz.UserCouponRepo), new(*userCouponRepo)),
)

type Data struct {
	db     *gorm.DB
	logger *slog.Logger
}

func (d *Data) DB(ctx context.Context) *gorm.DB { return d.db.WithContext(ctx) }

func NewData(logger *slog.Logger) (*Data, func(), error) {
	dsn := "root:root@tcp(43.142.57.35:13316)/shop_coupon?parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	d := &Data{db: db, logger: logger}
	return d, func() { sqlDB, _ := d.db.DB(); sqlDB.Close() }, nil
}

// ============ POs ============

type couponPO struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	Name         string `gorm:"column:name;type:varchar(100);not null"`
	Type         int32  `gorm:"column:type;not null;default:1"`
	Amount       int64  `gorm:"column:amount;not null"`
	MinAmount    int64  `gorm:"column:min_amount;default:0"`
	GoodsID      int64  `gorm:"column:goods_id;default:0"`
	Total        int32  `gorm:"column:total;not null"`
	Received     int32  `gorm:"column:received;default:0"`
	ExpireDays   int64  `gorm:"column:expire_days;not null"`
	PerUserLimit int32  `gorm:"column:per_user_limit;default:0"`
	StartTime    string `gorm:"column:start_time;type:varchar(20)"`
	EndTime      string `gorm:"column:end_time;type:varchar(20)"`
	CreatedAt    int64  `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt    int64  `gorm:"column:updated_at;autoUpdateTime:milli"`
}

func (couponPO) TableName() string { return "coupons" }

func (po *couponPO) toBiz() *biz.Coupon {
	return &biz.Coupon{
		ID: po.ID, Name: po.Name, Type: biz.CouponType(po.Type),
		Amount: po.Amount, MinAmount: po.MinAmount, GoodsID: po.GoodsID,
		Total: po.Total, Received: po.Received, ExpireDays: po.ExpireDays,
		PerUserLimit: po.PerUserLimit, StartTime: po.StartTime, EndTime: po.EndTime,
		CreatedAt: time.UnixMilli(po.CreatedAt), UpdatedAt: time.UnixMilli(po.UpdatedAt),
	}
}

type userCouponPO struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	UserID     int64  `gorm:"column:user_id;index;not null"`
	CouponID   int64  `gorm:"column:coupon_id;not null"`
	CouponName string `gorm:"column:coupon_name;type:varchar(100)"`
	Amount     int64  `gorm:"column:amount;not null"`
	MinAmount  int64  `gorm:"column:min_amount;default:0"`
	GoodsID    int64  `gorm:"column:goods_id;default:0"`
	Status     int32  `gorm:"column:status;default:1"`
	OrderID    int64  `gorm:"column:order_id;default:0"`
	UsedAt     *int64 `gorm:"column:used_at"`
	ExpireAt   int64  `gorm:"column:expire_at;not null"`
	CreatedAt  int64  `gorm:"column:created_at;autoCreateTime:milli"`
}

func (userCouponPO) TableName() string { return "user_coupons" }

func (po *userCouponPO) toBiz() *biz.UserCoupon {
	uc := &biz.UserCoupon{
		ID: po.ID, UserID: po.UserID, CouponID: po.CouponID, CouponName: po.CouponName,
		Amount: po.Amount, MinAmount: po.MinAmount, GoodsID: po.GoodsID,
		Status: biz.CouponStatus(po.Status), OrderID: po.OrderID,
		ExpireAt: time.UnixMilli(po.ExpireAt), CreatedAt: time.UnixMilli(po.CreatedAt),
	}
	if po.UsedAt != nil {
		t := time.UnixMilli(*po.UsedAt)
		uc.UsedAt = &t
	}
	return uc
}

// ============ couponRepo ============

type couponRepo struct{ data *Data }

func NewCouponRepo(data *Data) *couponRepo { return &couponRepo{data: data} }

func (r *couponRepo) Create(ctx context.Context, c *biz.Coupon) (*biz.Coupon, error) {
	po := &couponPO{
		Name: c.Name, Type: int32(c.Type), Amount: c.Amount, MinAmount: c.MinAmount,
		GoodsID: c.GoodsID, Total: c.Total, ExpireDays: c.ExpireDays,
		PerUserLimit: c.PerUserLimit, StartTime: c.StartTime, EndTime: c.EndTime,
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *couponRepo) Update(ctx context.Context, c *biz.Coupon) (*biz.Coupon, error) {
	updates := map[string]interface{}{
		"name": c.Name, "type": int32(c.Type), "amount": c.Amount,
		"min_amount": c.MinAmount, "goods_id": c.GoodsID, "total": c.Total,
		"expire_days": c.ExpireDays, "per_user_limit": c.PerUserLimit,
		"start_time": c.StartTime, "end_time": c.EndTime,
	}
	if err := r.data.DB(ctx).Model(&couponPO{}).Where("id = ?", c.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, c.ID)
}

func (r *couponRepo) Delete(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Delete(&couponPO{}, id).Error
}

func (r *couponRepo) FindActiveByType(ctx context.Context, couponType biz.CouponType) ([]*biz.Coupon, error) {
	var pos []couponPO
	if err := r.data.DB(ctx).Where("type = ?", int32(couponType)).Find(&pos).Error; err != nil {
		return nil, err
	}
	items := make([]*biz.Coupon, len(pos))
	for i := range pos { items[i] = pos[i].toBiz() }
	return items, nil
}

func (r *couponRepo) FindByID(ctx context.Context, id int64) (*biz.Coupon, error) {
	var po couponPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *couponRepo) List(ctx context.Context, filter *biz.CouponListFilter) ([]*biz.Coupon, int32, error) {
	q := r.data.DB(ctx).Model(&couponPO{})
	if filter.Type > 0 {
		q = q.Where("type = ?", int32(filter.Type))
	}
	if filter.GoodsID > 0 {
		q = q.Where("goods_id = ? OR goods_id = 0", filter.GoodsID)
	}
	var total int64; q.Count(&total)
	var pos []couponPO
	q.Order("created_at DESC").Limit(int(filter.PageSize)).Offset(int((filter.Page-1)*filter.PageSize)).Find(&pos)
	items := make([]*biz.Coupon, len(pos))
	for i := range pos { items[i] = pos[i].toBiz() }
	return items, int32(total), nil
}

func (r *couponRepo) IncrReceived(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Model(&couponPO{}).Where("id = ?", id).
		UpdateColumn("received", gorm.Expr("received + 1")).Error
}

// ============ userCouponRepo ============

type userCouponRepo struct{ data *Data }

func NewUserCouponRepo(data *Data) *userCouponRepo { return &userCouponRepo{data: data} }

func (r *userCouponRepo) Create(ctx context.Context, uc *biz.UserCoupon) (*biz.UserCoupon, error) {
	po := &userCouponPO{
		UserID: uc.UserID, CouponID: uc.CouponID, CouponName: uc.CouponName,
		Amount: uc.Amount, MinAmount: uc.MinAmount, GoodsID: uc.GoodsID,
		Status: int32(uc.Status), ExpireAt: uc.ExpireAt.UnixMilli(),
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *userCouponRepo) FindByID(ctx context.Context, id int64) (*biz.UserCoupon, error) {
	var po userCouponPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *userCouponRepo) CountByUserAndCoupon(ctx context.Context, userID, couponID int64) (int32, error) {
	var count int64
	if err := r.data.DB(ctx).Model(&userCouponPO{}).
		Where("user_id = ? AND coupon_id = ?", userID, couponID).Count(&count).Error; err != nil {
		return 0, err
	}
	return int32(count), nil
}

func (r *userCouponRepo) UpdateStatus(ctx context.Context, id int64, status biz.CouponStatus, orderID int64) error {
	updates := map[string]interface{}{"status": int32(status), "order_id": orderID}
	if status == biz.CouponStatusUsed {
		updates["used_at"] = time.Now().UnixMilli()
	}
	return r.data.DB(ctx).Model(&userCouponPO{}).Where("id = ?", id).Updates(updates).Error
}

func (r *userCouponRepo) List(ctx context.Context, filter *biz.UserCouponListFilter) ([]*biz.UserCoupon, int32, error) {
	q := r.data.DB(ctx).Model(&userCouponPO{}).Where("user_id = ?", filter.UserID)
	if filter.Status > 0 {
		q = q.Where("status = ?", int32(filter.Status))
	}
	var total int64; q.Count(&total)
	var pos []userCouponPO
	q.Order("created_at DESC").Limit(int(filter.PageSize)).Offset(int((filter.Page-1)*filter.PageSize)).Find(&pos)
	items := make([]*biz.UserCoupon, len(pos))
	for i := range pos { items[i] = pos[i].toBiz() }
	return items, int32(total), nil
}

func (r *userCouponRepo) CountAvailable(ctx context.Context, userID int64) (int32, error) {
	var count int64
	if err := r.data.DB(ctx).Model(&userCouponPO{}).
		Where("user_id = ? AND status = ?", userID, int32(biz.CouponStatusAvailable)).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int32(count), nil
}
