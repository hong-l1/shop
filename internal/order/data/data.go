package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/order/biz"
)

var ProviderSet = wire.NewSet(NewData, NewOrderRepo, wire.Bind(new(biz.OrderRepo), new(*orderRepo)))

type Data struct{ db *gorm.DB; logger *slog.Logger }
func (d *Data) DB(ctx context.Context) *gorm.DB { return d.db.WithContext(ctx) }

func NewData(logger *slog.Logger) (*Data, func(), error) {
	db, _ := gorm.Open(mysql.Open("root:root@tcp(43.142.57.35:13316)/shop_order?parseTime=True&loc=Local"), &gorm.Config{})
	d := &Data{db: db, logger: logger}
	return d, func() { sqlDB, _ := d.db.DB(); sqlDB.Close() }, nil
}

type orderPO struct {
	ID               int64  `gorm:"primaryKey;autoIncrement"`
	Number           string `gorm:"column:number;type:varchar(32);uniqueIndex;not null"`
	UserID           int64  `gorm:"column:user_id;index;not null"`
	Price            int64  `gorm:"column:price"`
	CouponPrice      int64  `gorm:"column:coupon_price"`
	ActualPrice      int64  `gorm:"column:actual_price"`
	PayType          int32  `gorm:"column:pay_type"`
	PayNumber        string `gorm:"column:pay_number;type:varchar(64)"`
	Status           int32  `gorm:"column:status;default:1"`
	UserCouponID     int64  `gorm:"column:user_coupon_id;default:0"`
	TrackingNo       string `gorm:"column:tracking_no;type:varchar(100)"`
	Carrier          string `gorm:"column:carrier;type:varchar(50)"`
	ConsigneeName    string `gorm:"column:consignee_name;type:varchar(50)"`
	ConsigneePhone   string `gorm:"column:consignee_phone;type:varchar(20)"`
	ConsigneeAddress string `gorm:"column:consignee_address;type:varchar(500)"`
	Remark           string `gorm:"column:remark;type:varchar(500)"`
	CreatedAt        int64  `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt        int64  `gorm:"column:updated_at;autoUpdateTime:milli"`
	PaidAt           *int64 `gorm:"column:paid_at"`
	ShippedAt        *int64 `gorm:"column:shipped_at"`
	ReceivedAt       *int64 `gorm:"column:received_at"`
}
func (orderPO) TableName() string { return "orders" }

func (po *orderPO) toBiz() *biz.Order {
	o := &biz.Order{ID: po.ID, Number: po.Number, UserID: po.UserID, Price: po.Price, CouponPrice: po.CouponPrice, ActualPrice: po.ActualPrice, PayType: biz.PayType(po.PayType), PayNumber: po.PayNumber, Status: biz.OrderStatus(po.Status), UserCouponID: po.UserCouponID, TrackingNo: po.TrackingNo, Carrier: po.Carrier, ConsigneeName: po.ConsigneeName, ConsigneePhone: po.ConsigneePhone, ConsigneeAddress: po.ConsigneeAddress, Remark: po.Remark, CreatedAt: time.UnixMilli(po.CreatedAt), UpdatedAt: time.UnixMilli(po.UpdatedAt)}
	if po.PaidAt != nil { t := time.UnixMilli(*po.PaidAt); o.PaidAt = &t }
	if po.ShippedAt != nil { t := time.UnixMilli(*po.ShippedAt); o.ShippedAt = &t }
	if po.ReceivedAt != nil { t := time.UnixMilli(*po.ReceivedAt); o.ReceivedAt = &t }
	return o
}

type orderGoodsPO struct {
	ID int64 `gorm:"primaryKey;autoIncrement"`; OrderID int64 `gorm:"column:order_id;index;not null"`
	GoodsID int64 `gorm:"column:goods_id"`; GoodsName string `gorm:"column:goods_name;type:varchar(200)"`; GoodsImage string `gorm:"column:goods_image;type:varchar(500)"`
	SkuID int64 `gorm:"column:sku_id"`; Count int32 `gorm:"column:count"`; Price int64 `gorm:"column:price"`; CouponPrice int64 `gorm:"column:coupon_price"`; ActualPrice int64 `gorm:"column:actual_price"`; Remark string `gorm:"column:remark;type:varchar(500)"`
}
func (orderGoodsPO) TableName() string { return "order_goods" }

type orderRepo struct{ data *Data }
func NewOrderRepo(data *Data) *orderRepo { return &orderRepo{data: data} }

func (r *orderRepo) Create(ctx context.Context, o *biz.Order) (*biz.Order, error) {
	po := &orderPO{Number: o.Number, UserID: o.UserID, Price: o.Price, CouponPrice: o.CouponPrice, ActualPrice: o.ActualPrice, Status: int32(o.Status), UserCouponID: o.UserCouponID, ConsigneeName: o.ConsigneeName, ConsigneePhone: o.ConsigneePhone, ConsigneeAddress: o.ConsigneeAddress, Remark: o.Remark}
	if err := r.data.DB(ctx).Create(po).Error; err != nil { return nil, err }
	return po.toBiz(), nil
}
func (r *orderRepo) CreateGoods(ctx context.Context, goods []*biz.OrderGoods) error {
	pos := make([]*orderGoodsPO, len(goods))
	for i, g := range goods { pos[i] = &orderGoodsPO{OrderID: g.OrderID, GoodsID: g.GoodsID, GoodsName: g.GoodsName, GoodsImage: g.GoodsImage, SkuID: g.SkuID, Count: g.Count, Price: g.Price, CouponPrice: g.CouponPrice, ActualPrice: g.ActualPrice, Remark: g.Remark} }
	return r.data.DB(ctx).Create(pos).Error
}
func (r *orderRepo) UpdateStatus(ctx context.Context, id int64, status biz.OrderStatus) error {
	return r.data.DB(ctx).Model(&orderPO{}).Where("id = ?", id).Update("status", int32(status)).Error
}
func (r *orderRepo) UpdatePayStatus(ctx context.Context, id int64, status biz.OrderStatus, payNumber string) error {
	return r.data.DB(ctx).Model(&orderPO{}).Where("id = ?", id).Updates(map[string]interface{}{"status": int32(status), "pay_number": payNumber, "paid_at": time.Now().UnixMilli()}).Error
}
func (r *orderRepo) ShipOrder(ctx context.Context, id int64, trackingNo, carrier string) error {
	return r.data.DB(ctx).Model(&orderPO{}).Where("id = ?", id).Updates(map[string]interface{}{"status": int32(biz.OrderStatusShipped), "tracking_no": trackingNo, "carrier": carrier, "shipped_at": time.Now().UnixMilli()}).Error
}
func (r *orderRepo) ReceiveOrder(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Model(&orderPO{}).Where("id = ?", id).Updates(map[string]interface{}{"status": int32(biz.OrderStatusReceived), "received_at": time.Now().UnixMilli()}).Error
}
func (r *orderRepo) FindByID(ctx context.Context, id int64) (*biz.Order, error) {
	var po orderPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil { return nil, err }
	return po.toBiz(), nil
}
func (r *orderRepo) FindByNumber(ctx context.Context, number string) (*biz.Order, error) {
	var po orderPO
	if err := r.data.DB(ctx).Where("number = ?", number).First(&po).Error; err != nil { return nil, err }
	return po.toBiz(), nil
}
func (r *orderRepo) FindGoodsByOrderID(ctx context.Context, orderID int64) ([]*biz.OrderGoods, error) {
	var pos []orderGoodsPO
	if err := r.data.DB(ctx).Where("order_id = ?", orderID).Find(&pos).Error; err != nil { return nil, err }
	goods := make([]*biz.OrderGoods, len(pos))
	for i := range pos { goods[i] = &biz.OrderGoods{ID: pos[i].ID, OrderID: pos[i].OrderID, GoodsID: pos[i].GoodsID, GoodsName: pos[i].GoodsName, GoodsImage: pos[i].GoodsImage, SkuID: pos[i].SkuID, Count: pos[i].Count, Price: pos[i].Price, CouponPrice: pos[i].CouponPrice, ActualPrice: pos[i].ActualPrice, Remark: pos[i].Remark} }
	return goods, nil
}
func (r *orderRepo) List(ctx context.Context, f *biz.OrderListFilter) ([]*biz.Order, int32, error) {
	q := r.data.DB(ctx).Model(&orderPO{})
	if f.UserID > 0 { q = q.Where("user_id = ?", f.UserID) }
	if f.Status > 0 { q = q.Where("status = ?", int32(f.Status)) }
	if f.Number != "" { q = q.Where("number = ?", f.Number) }
	var total int64; q.Count(&total)
	var pos []orderPO
	q.Order("created_at DESC").Limit(int(f.PageSize)).Offset(int((f.Page-1)*f.PageSize)).Find(&pos)
	orders := make([]*biz.Order, len(pos))
	for i := range pos { orders[i] = pos[i].toBiz() }
	return orders, int32(total), nil
}
