package biz

import (
	"context"
	"encoding/json"
	"shop/internal/pkg/hash"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
)

var (
	// ErrUserNotFound is returned when a user does not exist.
	ErrUserNotFound = errors.NotFound("USER_NOT_FOUND", "user not found")
	// ErrUserAlreadyExists is returned when a username already exists.
	ErrUserAlreadyExists = errors.BadRequest("USER_ALREADY_EXISTS", "user already exists")
	// ErrUserInvalidArgument is returned when a user request is invalid.
	ErrUserInvalidArgument = errors.BadRequest("USER_INVALID_ARGUMENT", "invalid user argument")
	// ErrUserWrongPassword is returned when login password is incorrect.
	ErrUserWrongPassword = errors.BadRequest("USER_WRONG_PASSWORD", "wrong password")
	// ErrUserWrongAnswer is returned when secret answer does not match.
	ErrUserWrongAnswer = errors.BadRequest("USER_WRONG_ANSWER", "wrong secret answer")
)

// User is a User domain model.
type User struct {
	ID           int64
	Name         string
	Password     string
	Avatar       string
	Sex          int32
	Phone        string
	Role         string
	SecretAnswer string
	CreateTime   time.Time
	UpdateTime   time.Time
}

// UserRepo is a User repository interface.
type UserRepo interface {
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByName(ctx context.Context, name string) (*User, error)
	CreateUser(ctx context.Context, user *User) (*User, error)
	UpdateUser(ctx context.Context, user *User) (*User, error)
	UpdatePassword(ctx context.Context, id int64, password string) error
	DeleteUser(ctx context.Context, id int64) error
}

// UserUsecase is a User usecase.
type UserUsecase struct {
	repo    UserRepo
	tm      TxManager
	outbox  OutboxRepo
	topic   string
}

// NewUserUsecase creates a User usecase.
func NewUserUsecase(repo UserRepo, tm TxManager, outbox OutboxRepo, topic string) *UserUsecase {
	return &UserUsecase{repo: repo, tm: tm, outbox: outbox, topic: topic}
}

// Login authenticates a user by name and password.
func (uc *UserUsecase) Login(ctx context.Context, name, password string) (*User, error) {
	user, err := uc.repo.FindByName(ctx, name)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if !hash.CheckPassword(user.Password, password) {
		return nil, ErrUserWrongPassword
	}
	return user, nil
}

// Register creates a new user account and publishes a UserRegistered event via outbox.
func (uc *UserUsecase) Register(ctx context.Context, user *User) (*User, error) {
	if err := validateUser(user); err != nil {
		return nil, err
	}
	existing, _ := uc.repo.FindByName(ctx, user.Name)
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}
	hashed, err := hash.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	user.Password = hashed

	messageID := uuid.New().String()
	var created *User
	err = uc.tm.WithTx(ctx, func(ctx context.Context) error {
		u, e := uc.repo.CreateUser(ctx, user)
		if e != nil {
			return e
		}
		created = u

		payload, _ := json.Marshal(map[string]any{
			"message_id": messageID,
			"user_id":    u.ID,
			"user_name":  u.Name,
			"timestamp":  time.Now().UnixMilli(),
		})
		return uc.outbox.Insert(ctx, &OutboxEntry{
			MessageID: messageID,
			Topic:     uc.topic,
			Payload:   string(payload),
		})
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// UpdatePassword updates a user's password after verifying the secret answer.
func (uc *UserUsecase) UpdatePassword(ctx context.Context, id int64, answer, newPassword string) error {
	user, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}
	if user.SecretAnswer != answer {
		return ErrUserWrongAnswer
	}
	hashed, err := hash.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return uc.repo.UpdatePassword(ctx, id, hashed)
}

// UpdateInfo updates user profile information.
func (uc *UserUsecase) UpdateInfo(ctx context.Context, user *User) error {
	if user == nil || user.ID <= 0 {
		return ErrUserInvalidArgument
	}
	existing, err := uc.repo.FindByID(ctx, user.ID)
	if err != nil {
		return ErrUserNotFound
	}
	if user.Name != "" {
		existing.Name = user.Name
	}
	if user.Avatar != "" {
		existing.Avatar = user.Avatar
	}
	if user.Sex != 0 {
		existing.Sex = user.Sex
	}
	if user.Phone != "" {
		existing.Phone = user.Phone
	}
	_, err = uc.repo.UpdateUser(ctx, existing)
	return err
}

// GetUserInfo returns user info by ID.
func (uc *UserUsecase) GetUserInfo(ctx context.Context, id int64) (*User, error) {
	if id <= 0 {
		return nil, ErrUserInvalidArgument
	}
	return uc.repo.FindByID(ctx, id)
}

func validateUser(user *User) error {
	if user == nil || strings.TrimSpace(user.Name) == "" {
		return ErrUserInvalidArgument
	}
	if user.Password == "" {
		return ErrUserInvalidArgument
	}
	return nil
}
