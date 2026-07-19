package service

import (
	"context"

	pb "shop/api/aftersale/v1"
	"shop/internal/aftersale/biz"
)

type AftersaleServiceService struct {
	pb.UnimplementedAftersaleServiceServer
	uc *biz.AftersaleUsecase
}

func NewAftersaleServiceService(uc *biz.AftersaleUsecase) *AftersaleServiceService {
	return &AftersaleServiceService{uc: uc}
}

func (s *AftersaleServiceService) CreateRefund(ctx context.Context, req *pb.CreateRefundReq) (*pb.CreateRefundRes, error) {
	r, err := s.uc.CreateRefund(ctx, &biz.Refund{OrderID: req.GetOrderId(), UserID: req.GetUserId(), GoodsID: req.GetGoodsId(), Reason: req.GetReason(), Amount: req.GetAmount()})
	if err != nil { return nil, err }
	return &pb.CreateRefundRes{Id: r.ID}, nil
}
func (s *AftersaleServiceService) ApproveRefund(ctx context.Context, req *pb.ApproveRefundReq) (*pb.ApproveRefundRes, error) {
	return &pb.ApproveRefundRes{}, s.uc.ApproveRefund(ctx, req.GetId())
}
func (s *AftersaleServiceService) RejectRefund(ctx context.Context, req *pb.RejectRefundReq) (*pb.RejectRefundRes, error) {
	return &pb.RejectRefundRes{}, s.uc.RejectRefund(ctx, req.GetId(), req.GetReason())
}
func (s *AftersaleServiceService) ReturnGoods(ctx context.Context, req *pb.ReturnGoodsReq) (*pb.ReturnGoodsRes, error) {
	return &pb.ReturnGoodsRes{}, s.uc.ReturnGoods(ctx, req.GetId(), req.GetTrackingNo(), req.GetCarrier())
}
func (s *AftersaleServiceService) CompleteRefund(ctx context.Context, req *pb.CompleteRefundReq) (*pb.CompleteRefundRes, error) {
	return &pb.CompleteRefundRes{}, s.uc.CompleteRefund(ctx, req.GetId())
}
func (s *AftersaleServiceService) GetRefund(ctx context.Context, req *pb.GetRefundReq) (*pb.GetRefundRes, error) {
	r, err := s.uc.GetRefund(ctx, req.GetId())
	if err != nil { return nil, err }
	return &pb.GetRefundRes{Refund: toPB(r)}, nil
}
func (s *AftersaleServiceService) ListRefunds(ctx context.Context, req *pb.ListRefundsReq) (*pb.ListRefundsRes, error) {
	items, total, err := s.uc.ListRefunds(ctx, &biz.RefundFilter{
		UserID: req.GetUserId(), OrderID: req.GetOrderId(), Status: biz.RefundStatus(req.GetStatus()),
		Page: req.GetPage(), PageSize: req.GetPageSize(),
	})
	if err != nil { return nil, err }
	pbItems := make([]*pb.RefundInfo, len(items))
	for i, r := range items { pbItems[i] = toPB(r) }
	return &pb.ListRefundsRes{Items: pbItems, Total: total, Page: req.GetPage(), PageSize: req.GetPageSize()}, nil
}

func toPB(r *biz.Refund) *pb.RefundInfo {
	p := &pb.RefundInfo{Id: r.ID, OrderId: r.OrderID, UserId: r.UserID, GoodsId: r.GoodsID, Reason: r.Reason, Amount: r.Amount, Status: pb.RefundStatus(r.Status), RejectReason: r.RejectReason, ReturnTracking: r.ReturnTracking, ReturnCarrier: r.ReturnCarrier, CreatedAt: r.CreatedAt.UnixMilli(), UpdatedAt: r.UpdatedAt.UnixMilli()}
	if r.ApprovedAt != nil { p.ApprovedAt = r.ApprovedAt.UnixMilli() }
	if r.ReturnedAt != nil { p.ReturnedAt = r.ReturnedAt.UnixMilli() }
	if r.CompletedAt != nil { p.CompletedAt = r.CompletedAt.UnixMilli() }
	return p
}
