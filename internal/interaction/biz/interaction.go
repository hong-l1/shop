package biz

import (
	"context"

	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrInvalidArgument = errors.BadRequest("INTERACTION_INVALID_ARGUMENT", "invalid argument")
	ErrCommentNotFound = errors.NotFound("COMMENT_NOT_FOUND", "comment not found")
)

// InteractionUsecase handles interaction business logic.
type InteractionUsecase struct {
	repo InteractionRepo
}

// NewInteractionUsecase creates an InteractionUsecase.
func NewInteractionUsecase(repo InteractionRepo) *InteractionUsecase {
	return &InteractionUsecase{repo: repo}
}

// InteractionRepo is the repository interface for interactions.
type InteractionRepo interface {
	Find(ctx context.Context, userID, objID int64, objType, action int32) (*ToggleInfo, error)
	Toggle(ctx context.Context, userID, objID int64, objType, action int32) (bool, error)
	ListToggles(ctx context.Context, action, objType int32, userID int64, page, pageSize int32) ([]*ToggleInfo, int32, error)

	CreateComment(ctx context.Context, userID, objID int64, objType int32, content string, parentID int64) (int64, error)
	DeleteComment(ctx context.Context, id int64) error
	ListComments(ctx context.Context, objID int64, objType int32, page, pageSize int32) ([]*CommentInfo, int32, error)
}

// ToggleInfo represents a toggle record (like/favorite).
type ToggleInfo struct {
	ID        int64
	UserID    int64
	ObjID     int64
	ObjType   int32
	Action    int32
	CreatedAt int64
}

// CommentInfo represents a comment record.
type CommentInfo struct {
	ID         int64
	UserID     int64
	UserName   string
	UserAvatar string
	Content    string
	ParentID   int64
	LikeCount  int64
	ReplyCount int64
	CreatedAt  int64
}

// ============ Toggle ============

func (uc *InteractionUsecase) Toggle(ctx context.Context, userID, objID int64, objType, action int32) (bool, error) {
	if userID <= 0 || objID <= 0 || objType <= 0 || action <= 0 {
		return false, ErrInvalidArgument
	}
	return uc.repo.Toggle(ctx, userID, objID, objType, action)
}

func (uc *InteractionUsecase) ListToggles(ctx context.Context, action, objType int32, userID int64, page, pageSize int32) ([]*ToggleInfo, int32, error) {
	return uc.repo.ListToggles(ctx, action, objType, userID, page, pageSize)
}

// ============ Comment ============

func (uc *InteractionUsecase) CreateComment(ctx context.Context, userID, objID int64, objType int32, content string, parentID int64) (int64, error) {
	if userID <= 0 || objID <= 0 || objType <= 0 {
		return 0, ErrInvalidArgument
	}
	if content == "" {
		return 0, ErrInvalidArgument
	}
	return uc.repo.CreateComment(ctx, userID, objID, objType, content, parentID)
}

func (uc *InteractionUsecase) DeleteComment(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	return uc.repo.DeleteComment(ctx, id)
}

func (uc *InteractionUsecase) ListComments(ctx context.Context, objID int64, objType int32, page, pageSize int32) ([]*CommentInfo, int32, error) {
	return uc.repo.ListComments(ctx, objID, objType, page, pageSize)
}
