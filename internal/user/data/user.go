package data

import (
	"context"
	"shop/internal/user/biz"
)

// userPO is the GORM persistent object for the users table.
type userPO struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	Name         string `gorm:"column:name;type:varchar(50);uniqueIndex;not null"`
	Password     string `gorm:"column:password;type:varchar(255);not null"`
	Avatar       string `gorm:"column:avatar;type:varchar(255)"`
	Sex          int32  `gorm:"column:sex;type:tinyint;default:0"`

	Role         string `gorm:"column:role;type:varchar(20);default:user"`
	SecretAnswer string `gorm:"column:secret_answer;type:varchar(255)"`
	CreateTime   int64  `gorm:"column:create_time;autoCreateTime:milli"`
	UpdateTime   int64  `gorm:"column:update_time;autoUpdateTime:milli"`
}

func (userPO) TableName() string {
	return "users"
}

// toBiz converts PO to biz domain model.
func (po *userPO) toBiz() *biz.User {
	return &biz.User{
		ID:           po.ID,
		Name:         po.Name,
		Password:     po.Password,
		Avatar:       po.Avatar,
		Sex:          po.Sex,

		Role:         po.Role,
		SecretAnswer: po.SecretAnswer,
	}
}

// toPO converts biz domain model to PO.
func toPO(u *biz.User) *userPO {
	return &userPO{
		ID:           u.ID,
		Name:         u.Name,
		Password:     u.Password,
		Avatar:       u.Avatar,
		Sex:          u.Sex,

		Role:         u.Role,
		SecretAnswer: u.SecretAnswer,
	}
}

var _ biz.UserRepo = (*userRepo)(nil)

type userRepo struct {
	data *Data
}

// NewUserRepo creates a UserRepo implementation.
func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*biz.User, error) {
	var po userPO
	if err := r.data.DB(ctx).First(&po, id).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *userRepo) FindByName(ctx context.Context, name string) (*biz.User, error) {
	var po userPO
	if err := r.data.DB(ctx).Where("name = ?", name).First(&po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *userRepo) CreateUser(ctx context.Context, user *biz.User) (*biz.User, error) {
	po := toPO(user)
	if err := r.data.DB(ctx).Create(po).Error; err != nil {
		return nil, err
	}
	return po.toBiz(), nil
}

func (r *userRepo) UpdateUser(ctx context.Context, user *biz.User) (*biz.User, error) {
	po := toPO(user)
	if err := r.data.DB(ctx).Model(&userPO{}).Where("id = ?", po.ID).Updates(po).Error; err != nil {
		return nil, err
	}
	// re-fetch to return latest data
	return r.FindByID(ctx, user.ID)
}

func (r *userRepo) UpdatePassword(ctx context.Context, id int64, password string) error {
	return r.data.DB(ctx).
		Model(&userPO{}).
		Where("id = ?", id).
		Update("password", password).Error
}

func (r *userRepo) DeleteUser(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Delete(&userPO{}, id).Error
}

func (r *userRepo) AdminExists(ctx context.Context) (bool, error) {
	var count int64
	if err := r.data.DB(ctx).Model(&userPO{}).Where("role = ?", "admin").Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
