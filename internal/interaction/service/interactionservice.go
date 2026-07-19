package service

import (
	"context"

	pb "shop/api/interaction/v1"
	"shop/internal/interaction/biz"
)

type contextKey string

// CtxKeyUserID is the context key for JWT user_id.
const CtxKeyUserID contextKey = "user_id"

type InteractionServiceService struct {
	pb.UnimplementedInteractionServiceServer
	uc *biz.InteractionUsecase
}

func NewInteractionServiceService(uc *biz.InteractionUsecase) *InteractionServiceService {
	return &InteractionServiceService{uc: uc}
}

func userIDFromCtx(ctx context.Context) int64 {
	if v, ok := ctx.Value(CtxKeyUserID).(int64); ok {
		return v
	}
	return 0
}

// ============ Toggle ============

func (s *InteractionServiceService) Toggle(ctx context.Context, req *pb.ToggleReq) (*pb.ToggleRes, error) {
	active, err := s.uc.Toggle(ctx, userIDFromCtx(ctx), req.GetObjId(), req.GetObjType(), req.GetAction())
	if err != nil {
		return nil, err
	}
	return &pb.ToggleRes{Active: active}, nil
}

func (s *InteractionServiceService) ListToggles(ctx context.Context, req *pb.ListTogglesReq) (*pb.ListTogglesRes, error) {
	items, total, err := s.uc.ListToggles(ctx, req.GetAction(), req.GetObjType(), userIDFromCtx(ctx), req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.ToggleInfo, len(items))
	for i, t := range items {
		pbItems[i] = &pb.ToggleInfo{
			Id:        t.ID,
			UserId:    t.UserID,
			ObjId:     t.ObjID,
			ObjType:   t.ObjType,
			Action:    t.Action,
			CreatedAt: t.CreatedAt,
		}
	}
	return &pb.ListTogglesRes{Items: pbItems, Total: total}, nil
}

// ============ Comment ============

func (s *InteractionServiceService) CreateComment(ctx context.Context, req *pb.CreateCommentReq) (*pb.CreateCommentRes, error) {
	id, err := s.uc.CreateComment(ctx, userIDFromCtx(ctx), req.GetObjId(), req.GetObjType(), req.GetContent(), req.GetParentId())
	if err != nil {
		return nil, err
	}
	return &pb.CreateCommentRes{Id: id}, nil
}

func (s *InteractionServiceService) DeleteComment(ctx context.Context, req *pb.DeleteCommentReq) (*pb.DeleteCommentRes, error) {
	if err := s.uc.DeleteComment(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &pb.DeleteCommentRes{}, nil
}

func (s *InteractionServiceService) ListComments(ctx context.Context, req *pb.ListCommentsReq) (*pb.ListCommentsRes, error) {
	comments, total, err := s.uc.ListComments(ctx, req.GetObjId(), req.GetObjType(), req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.CommentInfo, len(comments))
	for i, c := range comments {
		pbItems[i] = &pb.CommentInfo{
			Id:         c.ID,
			UserId:     c.UserID,
			UserName:   c.UserName,
			UserAvatar: c.UserAvatar,
			Content:    c.Content,
			ParentId:   c.ParentID,
			LikeCount:  c.LikeCount,
			ReplyCount: c.ReplyCount,
			CreatedAt:  c.CreatedAt,
		}
	}
	return &pb.ListCommentsRes{Items: pbItems, Total: total}, nil
}
