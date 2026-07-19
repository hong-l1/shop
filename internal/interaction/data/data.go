package data

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"shop/internal/interaction/biz"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewInteractionRepo,
	wire.Bind(new(biz.InteractionRepo), new(*interactionRepo)),
)

// Data is an aggregated container for data layer resources.
type Data struct {
	db     *gorm.DB
	logger *slog.Logger
}

// DB returns the *gorm.DB with context.
func (d *Data) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

// NewData initializes database connection.
func NewData(logger *slog.Logger) (*Data, func(), error) {
	d := &Data{logger: logger}

	dsn := "root:root@tcp(43.142.57.35:13316)/shop_interaction?parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	d.db = db

	cleanup := func() {
		d.logger.Info("closing the data resources")
		sqlDB, err := d.db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
	return d, cleanup, nil
}

// ============ GORM PO ============

// togglePO is the GORM persistent object for the interactions table.
type togglePO struct {
	ID        int64 `gorm:"primaryKey;autoIncrement"`
	UserID    int64 `gorm:"column:user_id;index:idx_user_obj_action;not null"`
	ObjID     int64 `gorm:"column:obj_id;index:idx_user_obj_action;not null"`
	ObjType   int32 `gorm:"column:obj_type;index:idx_user_obj_action;not null"`
	Action    int32 `gorm:"column:action;index:idx_user_obj_action;not null"`
	CreatedAt int64 `gorm:"column:created_at;autoCreateTime:milli"`
}

func (togglePO) TableName() string { return "interactions" }

func (po *togglePO) toBiz() *biz.ToggleInfo {
	return &biz.ToggleInfo{
		ID:        po.ID,
		UserID:    po.UserID,
		ObjID:     po.ObjID,
		ObjType:   po.ObjType,
		Action:    po.Action,
		CreatedAt: po.CreatedAt,
	}
}

// commentPO is the GORM persistent object for the comments table.
type commentPO struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	UserID    int64  `gorm:"column:user_id;index;not null"`
	ObjID     int64  `gorm:"column:obj_id;index;not null"`
	ObjType   int32  `gorm:"column:obj_type;not null"`
	Content   string `gorm:"column:content;type:text;not null"`
	ParentID  int64  `gorm:"column:parent_id;default:0"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime:milli"`
}

func (commentPO) TableName() string { return "comments" }

func (po *commentPO) toBiz() *biz.CommentInfo {
	return &biz.CommentInfo{
		ID:        po.ID,
		UserID:    po.UserID,
		Content:   po.Content,
		ParentID:  po.ParentID,
		CreatedAt: po.CreatedAt,
	}
}

// interactionRepo implements biz.InteractionRepo.
type interactionRepo struct {
	data *Data
}

var _ biz.InteractionRepo = (*interactionRepo)(nil)

// NewInteractionRepo creates an InteractionRepo implementation.
func NewInteractionRepo(data *Data) *interactionRepo {
	return &interactionRepo{data: data}
}

// ============ Toggle ============

func (r *interactionRepo) Find(ctx context.Context, userID, objID int64, objType, action int32) (*biz.ToggleInfo, error) {
	var po togglePO
	err := r.data.DB(ctx).
		Where("user_id = ? AND obj_id = ? AND obj_type = ? AND action = ?", userID, objID, objType, action).
		First(&po).Error
	if err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *interactionRepo) Toggle(ctx context.Context, userID, objID int64, objType, action int32) (bool, error) {
	existing, err := r.Find(ctx, userID, objID, objType, action)
	if err == nil && existing != nil {
		r.data.DB(ctx).Delete(&togglePO{}, existing.ID)
		return false, nil
	}

	po := &togglePO{
		UserID:    userID,
		ObjID:     objID,
		ObjType:   objType,
		Action:    action,
		CreatedAt: time.Now().UnixMilli(),
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *interactionRepo) ListToggles(ctx context.Context, action, objType int32, userID int64, page, pageSize int32) ([]*biz.ToggleInfo, int32, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 0 {
		page = 1
	}
	var total int64
	query := r.data.DB(ctx).Model(&togglePO{}).
		Where("action = ? AND obj_type = ?", action, objType)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	query.Count(&total)

	var pos []togglePO
	if err := query.
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int((page - 1) * pageSize)).
		Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*biz.ToggleInfo, len(pos))
	for i := range pos {
		items[i] = pos[i].toBiz()
	}
	return items, int32(total), nil
}

// ============ Comment ============

func (r *interactionRepo) CreateComment(ctx context.Context, userID, objID int64, objType int32, content string, parentID int64) (int64, error) {
	po := &commentPO{
		UserID:    userID,
		ObjID:     objID,
		ObjType:   objType,
		Content:   content,
		ParentID:  parentID,
		CreatedAt: time.Now().UnixMilli(),
	}
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return 0, err
	}
	return po.ID, nil
}

func (r *interactionRepo) DeleteComment(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Delete(&commentPO{}, id).Error
}

func (r *interactionRepo) ListComments(ctx context.Context, objID int64, objType int32, page, pageSize int32) ([]*biz.CommentInfo, int32, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 0 {
		page = 1
	}
	var total int64
	query := r.data.DB(ctx).Model(&commentPO{}).
		Where("obj_id = ? AND obj_type = ?", objID, objType)
	query.Count(&total)

	var pos []commentPO
	if err := query.
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int((page - 1) * pageSize)).
		Find(&pos).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*biz.CommentInfo, len(pos))
	for i := range pos {
		items[i] = pos[i].toBiz()
	}
	return items, int32(total), nil
}
