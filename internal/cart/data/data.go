package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/cart/biz"
)

var ProviderSet = wire.NewSet(
	NewData,
	NewCartRepo,
	wire.Bind(new(biz.CartRepo), new(*cartRepo)),
)

type Data struct {
	db     *gorm.DB
	logger *slog.Logger
}

func (d *Data) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

func NewData(logger *slog.Logger) (*Data, func(), error) {
	dsn := "root:root@tcp(43.142.57.35:13316)/shop_cart?parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	d := &Data{db: db, logger: logger}
	cleanup := func() {
		sqlDB, _ := d.db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
	return d, cleanup, nil
}

// ============ PO ============

type cartPO struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	UserID     int64  `gorm:"column:user_id;index;not null"`
	GoodsID    int64  `gorm:"column:goods_id;not null"`
	GoodsName  string `gorm:"column:goods_name;type:varchar(200)"`
	GoodsImage string `gorm:"column:goods_image;type:varchar(500)"`
	SkuID      int64  `gorm:"column:sku_id;default:0"`
	Count      int32  `gorm:"column:count;not null;default:1"`
	Price      int64  `gorm:"column:price;not null"`
	Selected   bool   `gorm:"column:selected;not null;default:true"`
	CreatedAt  int64  `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt  int64  `gorm:"column:updated_at;autoUpdateTime:milli"`
}

func (cartPO) TableName() string { return "cart" }

func (po *cartPO) toBiz() *biz.CartItem {
	return &biz.CartItem{
		ID:         po.ID,
		UserID:     po.UserID,
		GoodsID:    po.GoodsID,
		GoodsName:  po.GoodsName,
		GoodsImage: po.GoodsImage,
		SkuID:      po.SkuID,
		Count:      po.Count,
		Price:      po.Price,
		Selected:   po.Selected,
		CreatedAt:  time.UnixMilli(po.CreatedAt),
		UpdatedAt:  time.UnixMilli(po.UpdatedAt),
	}
}

// ============ repo ============

type cartRepo struct {
	data *Data
}

func NewCartRepo(data *Data) *cartRepo {
	return &cartRepo{data: data}
}

func (r *cartRepo) AddItem(ctx context.Context, item *biz.CartItem) (*biz.CartItem, error) {
	po := &cartPO{
		UserID:     item.UserID,
		GoodsID:    item.GoodsID,
		GoodsName:  item.GoodsName,
		GoodsImage: item.GoodsImage,
		SkuID:      item.SkuID,
		Count:      item.Count,
		Price:      item.Price,
		Selected:   true,
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *cartRepo) FindByUserAndGoods(ctx context.Context, userID, goodsID, skuID int64) (*biz.CartItem, error) {
	var po cartPO
	if err := r.data.DB(ctx).
		Where("user_id = ? AND goods_id = ? AND sku_id = ?", userID, goodsID, skuID).
		First(&po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *cartRepo) UpdateItem(ctx context.Context, id int64, count int32, selected bool) error {
	return r.data.DB(ctx).Model(&cartPO{}).Where("id = ?", id).
		Updates(map[string]interface{}{"count": count, "selected": selected}).Error
}

func (r *cartRepo) DeleteItem(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Delete(&cartPO{}, id).Error
}

func (r *cartRepo) FindByUserID(ctx context.Context, userID int64) ([]*biz.CartItem, error) {
	var pos []cartPO
	if err := r.data.DB(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").Find(&pos).Error; err != nil {
		return nil, err
	}
	items := make([]*biz.CartItem, len(pos))
	for i := range pos {
		items[i] = pos[i].toBiz()
	}
	return items, nil
}

func (r *cartRepo) SelectAll(ctx context.Context, userID int64, selected bool) error {
	return r.data.DB(ctx).Model(&cartPO{}).
		Where("user_id = ?", userID).
		Update("selected", selected).Error
}

func (r *cartRepo) DeleteSelected(ctx context.Context, userID int64) (int32, error) {
	result := r.data.DB(ctx).Where("user_id = ? AND selected = ?", userID, true).
		Delete(&cartPO{})
	return int32(result.RowsAffected), result.Error
}
