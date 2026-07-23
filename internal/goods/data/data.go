package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/goods/biz"
	"shop/internal/goods/conf"
)

// cache TTLs
const (
	cacheTTLGoods      = 10 * time.Minute
	cacheTTLCategories = 30 * time.Minute
)

// cache key prefixes
const (
	cacheKeyGoods      = "goods:"
	cacheKeyCategories = "categories:all"
	cacheKeyCategoryBy = "categories:by_parent:"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewGoodsRepo,
	wire.Bind(new(biz.GoodsRepo), new(*goodsRepo)),
)

// Data is an aggregated container for data layer resources.
type Data struct {
	db     *gorm.DB
	rdb    *redis.Client
	logger *slog.Logger
}

// DB returns the *gorm.DB with context.
func (d *Data) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

// NewData initializes database and redis connections from config.
func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	d := &Data{logger: logger}

	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	d.db = db

	rdb := redis.NewClient(&redis.Options{
		Network:      c.Redis.Network,
		Addr:         c.Redis.Addr,
		ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	})
	d.rdb = rdb

	cleanup := func() {
		d.logger.Info("closing the data resources")
		sqlDB, _ := d.db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
		d.rdb.Close()
	}
	return d, cleanup, nil
}

// ============ GORM PO ============

type goodsPO struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	Name       string `gorm:"column:name;type:varchar(200);not null"`
	Price      int64  `gorm:"column:price;not null"`
	CategoryID int64  `gorm:"column:category_id;index;not null"`
	Brand      string `gorm:"column:brand;type:varchar(100)"`
	Stock      int32  `gorm:"column:stock;default:0"`
	Sale       int32  `gorm:"column:sale;default:0"`
	Tags       string `gorm:"column:tags;type:varchar(500)"`
	DetailInfo string `gorm:"column:detail_info;type:text"`
	CoverImage string `gorm:"column:cover_image;type:varchar(500)"`
	CreatedAt  int64  `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt  int64  `gorm:"column:updated_at;autoUpdateTime:milli"`
}

func (goodsPO) TableName() string { return "goods" }

func (po *goodsPO) toBiz() *biz.Goods {
	return &biz.Goods{
		ID:         po.ID,
		Name:       po.Name,
		Price:      po.Price,
		CategoryID: po.CategoryID,
		Brand:      po.Brand,
		Stock:      po.Stock,
		Sale:       po.Sale,
		Tags:       po.Tags,
		DetailInfo: po.DetailInfo,
		CoverImage: po.CoverImage,
		CreatedAt:  time.UnixMilli(po.CreatedAt),
		UpdatedAt:  time.UnixMilli(po.UpdatedAt),
	}
}

type imagePO struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	GoodsID   int64  `gorm:"column:goods_id;index;not null"`
	URL       string `gorm:"column:url;type:varchar(500);not null"`
	Sort      int32  `gorm:"column:sort;default:0"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime:milli"`
}

func (imagePO) TableName() string { return "goods_images" }

func (po *imagePO) toBiz() *biz.GoodsImage {
	return &biz.GoodsImage{
		ID:        po.ID,
		GoodsID:   po.GoodsID,
		URL:       po.URL,
		Sort:      po.Sort,
		CreatedAt: time.UnixMilli(po.CreatedAt),
	}
}

type categoryPO struct {
	ID       int64  `gorm:"primaryKey;autoIncrement"`
	Name     string `gorm:"column:name;type:varchar(100);not null"`
	ParentID int64  `gorm:"column:parent_id;index;default:0"`
	Level    int32  `gorm:"column:level;default:1"`
	IconURL  string `gorm:"column:icon_url;type:varchar(500)"`
	Sort     int32  `gorm:"column:sort;default:0"`
}

func (categoryPO) TableName() string { return "categories" }

func (po *categoryPO) toBiz() *biz.Category {
	return &biz.Category{
		ID:       po.ID,
		Name:     po.Name,
		ParentID: po.ParentID,
		Level:    po.Level,
		IconURL:  po.IconURL,
		Sort:     po.Sort,
	}
}

// goodsRepo implements biz.GoodsRepo.
type goodsRepo struct {
	data *Data
}

var _ biz.GoodsRepo = (*goodsRepo)(nil)

// NewGoodsRepo creates a GoodsRepo implementation.
func NewGoodsRepo(data *Data) *goodsRepo {
	return &goodsRepo{data: data}
}

func toGoodsPO(g *biz.Goods) *goodsPO {
	return &goodsPO{
		ID:         g.ID,
		Name:       g.Name,
		Price:      g.Price,
		CategoryID: g.CategoryID,
		Brand:      g.Brand,
		Stock:      g.Stock,
		Sale:       g.Sale,
		Tags:       g.Tags,
		DetailInfo: g.DetailInfo,
		CoverImage: g.CoverImage,
	}
}

// ========== cache helpers ==========

func (r *goodsRepo) getCache(ctx context.Context, key string, dest interface{}) bool {
	data, err := r.data.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	return json.Unmarshal(data, dest) == nil
}

func (r *goodsRepo) setCache(ctx context.Context, key string, val interface{}, ttl time.Duration) {
	data, _ := json.Marshal(val)
	r.data.rdb.Set(ctx, key, data, ttl)
}

func (r *goodsRepo) delCache(ctx context.Context, keys ...string) {
	r.data.rdb.Del(ctx, keys...)
}

// ============ Goods ============

func (r *goodsRepo) CreateGoods(ctx context.Context, g *biz.Goods) (*biz.Goods, error) {
	po := toGoodsPO(g)
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *goodsRepo) UpdateGoods(ctx context.Context, g *biz.Goods) (*biz.Goods, error) {
	po := toGoodsPO(g)
	if err := r.data.DB(ctx).Model(&goodsPO{}).Where("id = ?", po.ID).Updates(po).Error; err != nil {
		return nil, err
	}
	r.delCache(ctx, cacheKeyGoods+"*")
	return r.FindGoodsByID(ctx, g.ID)
}

func (r *goodsRepo) DeleteGoods(ctx context.Context, id int64) error {
	if err := r.data.DB(ctx).Delete(&goodsPO{}, id).Error; err != nil {
		return err
	}
	r.delCache(ctx, cacheKeyGoods+"*")
	return nil
}

func (r *goodsRepo) FindGoodsByID(ctx context.Context, id int64) (*biz.Goods, error) {
	key := fmt.Sprintf("%s%d", cacheKeyGoods, id)
	var g biz.Goods
	if r.getCache(ctx, key, &g) {
		return &g, nil
	}
	var po goodsPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}
	g = *po.toBiz()
	r.setCache(ctx, key, &g, cacheTTLGoods)
	return &g, nil
}

func (r *goodsRepo) ListGoods(ctx context.Context, categoryID int64, keyword, sort string, page, pageSize int32) ([]*biz.Goods, int32, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 0 {
		page = 1
	}
	query := r.data.DB(ctx).Model(&goodsPO{})
	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}
	if keyword != "" {
		q := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR tags LIKE ?", q, q)
	}
	switch sort {
	case "price_asc":
		query = query.Order("price ASC")
	case "price_desc":
		query = query.Order("price DESC")
	case "sale_desc":
		query = query.Order("sale DESC")
	default:
		query = query.Order("created_at DESC")
	}

	var total int64
	query.Count(&total)

	var pos []goodsPO
	if err := query.Limit(int(pageSize)).Offset(int((page - 1) * pageSize)).Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*biz.Goods, len(pos))
	for i := range pos {
		items[i] = pos[i].toBiz()
	}
	return items, int32(total), nil
}

// ============ Image ============

func (r *goodsRepo) CreateImage(ctx context.Context, img *biz.GoodsImage) (*biz.GoodsImage, error) {
	po := &imagePO{
		GoodsID:   img.GoodsID,
		URL:       img.URL,
		Sort:      img.Sort,
		CreatedAt: time.Now().UnixMilli(),
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *goodsRepo) DeleteImage(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Delete(&imagePO{}, id).Error
}

func (r *goodsRepo) ListImages(ctx context.Context, goodsID int64) ([]*biz.GoodsImage, error) {
	var pos []imagePO
	if err := r.data.DB(ctx).Where("goods_id = ?", goodsID).Order("sort ASC").Find(&pos).Error; err != nil {
		return nil, err
	}
	items := make([]*biz.GoodsImage, len(pos))
	for i := range pos {
		items[i] = pos[i].toBiz()
	}
	return items, nil
}

// ============ Category ============

func (r *goodsRepo) CreateCategory(ctx context.Context, c *biz.Category) (*biz.Category, error) {
	po := &categoryPO{
		Name:     c.Name,
		ParentID: c.ParentID,
		Level:    c.Level,
		IconURL:  c.IconURL,
		Sort:     c.Sort,
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	r.delCache(ctx, cacheKeyCategories, cacheKeyCategoryBy+"*")
	return po.toBiz(), nil
}

func (r *goodsRepo) UpdateCategory(ctx context.Context, c *biz.Category) (*biz.Category, error) {
	po := &categoryPO{
		ID:       c.ID,
		Name:     c.Name,
		ParentID: c.ParentID,
		Level:    c.Level,
		IconURL:  c.IconURL,
		Sort:     c.Sort,
	}
	if err := r.data.DB(ctx).Model(&categoryPO{}).Where("id = ?", po.ID).Updates(po).Error; err != nil {
		return nil, err
	}
	r.delCache(ctx, cacheKeyCategories, cacheKeyCategoryBy+"*")

	var result categoryPO
	r.data.DB(ctx).First(&result, po.ID)
	return result.toBiz(), nil
}

func (r *goodsRepo) DeleteCategory(ctx context.Context, id int64) error {
	if err := r.data.DB(ctx).Delete(&categoryPO{}, id).Error; err != nil {
		return err
	}
	r.delCache(ctx, cacheKeyCategories, cacheKeyCategoryBy+"*")
	return nil
}

func (r *goodsRepo) ListCategories(ctx context.Context, parentID int64) ([]*biz.Category, error) {
	var categories []*biz.Category
	cacheKey := fmt.Sprintf("%s%d", cacheKeyCategoryBy, parentID)
	if r.getCache(ctx, cacheKey, &categories) {
		return categories, nil
	}

	var pos []categoryPO
	if err := r.data.DB(ctx).Where("parent_id = ?", parentID).Order("sort ASC").Find(&pos).Error; err != nil {
		return nil, err
	}
	categories = make([]*biz.Category, len(pos))
	for i := range pos {
		categories[i] = pos[i].toBiz()
	}
	r.setCache(ctx, cacheKey, categories, cacheTTLCategories)
	return categories, nil
}

func (r *goodsRepo) GetAllCategories(ctx context.Context) ([]*biz.Category, error) {
	var categories []*biz.Category
	if r.getCache(ctx, cacheKeyCategories, &categories) {
		return categories, nil
	}

	var pos []categoryPO
	if err := r.data.DB(ctx).Order("level ASC, sort ASC").Find(&pos).Error; err != nil {
		return nil, err
	}
	categories = make([]*biz.Category, len(pos))
	for i := range pos {
		categories[i] = pos[i].toBiz()
	}
	r.setCache(ctx, cacheKeyCategories, categories, cacheTTLCategories)
	return categories, nil
}
