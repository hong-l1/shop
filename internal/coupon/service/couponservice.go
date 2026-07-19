package service

import (
	"context"

	pb "shop/api/coupon/v1"
	"shop/internal/coupon/biz"
)

// ============ CouponService ============

type CouponServiceService struct {
	pb.UnimplementedCouponServiceServer
	uc *biz.CouponUsecase
}

func NewCouponServiceService(uc *biz.CouponUsecase) *CouponServiceService {
	return &CouponServiceService{uc: uc}
}

func (s *CouponServiceService) CreateCoupon(ctx context.Context, req *pb.CreateCouponReq) (*pb.CreateCouponRes, error) {
	c, err := s.uc.CreateCoupon(ctx, &biz.Coupon{
		Name: req.GetName(), Type: biz.CouponType(req.GetType()),
		Amount: req.GetAmount(), MinAmount: req.GetMinAmount(),
		GoodsID: req.GetGoodsId(), Total: req.GetTotal(),
		ExpireDays: req.GetExpireDays(), PerUserLimit: req.GetPerUserLimit(),
		StartTime: req.GetStartTime(), EndTime: req.GetEndTime(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateCouponRes{Id: c.ID}, nil
}

func (s *CouponServiceService) UpdateCoupon(ctx context.Context, req *pb.UpdateCouponReq) (*pb.UpdateCouponRes, error) {
	_, err := s.uc.UpdateCoupon(ctx, &biz.Coupon{
		ID: req.GetId(), Name: req.GetName(), Type: biz.CouponType(req.GetType()),
		Amount: req.GetAmount(), MinAmount: req.GetMinAmount(),
		GoodsID: req.GetGoodsId(), Total: req.GetTotal(),
		ExpireDays: req.GetExpireDays(), PerUserLimit: req.GetPerUserLimit(),
		StartTime: req.GetStartTime(), EndTime: req.GetEndTime(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.UpdateCouponRes{}, nil
}

func (s *CouponServiceService) DeleteCoupon(ctx context.Context, req *pb.DeleteCouponReq) (*pb.DeleteCouponRes, error) {
	return &pb.DeleteCouponRes{}, s.uc.DeleteCoupon(ctx, req.GetId())
}

func (s *CouponServiceService) GetCoupon(ctx context.Context, req *pb.GetCouponReq) (*pb.GetCouponRes, error) {
	c, err := s.uc.GetCoupon(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &pb.GetCouponRes{Coupon: couponToPB(c)}, nil
}

func (s *CouponServiceService) ListCoupons(ctx context.Context, req *pb.ListCouponsReq) (*pb.ListCouponsRes, error) {
	items, total, err := s.uc.ListCoupons(ctx, &biz.CouponListFilter{
		Type: biz.CouponType(req.GetType()), GoodsID: req.GetGoodsId(),
		Page: req.GetPage(), PageSize: req.GetPageSize(),
	})
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.CouponInfo, len(items))
	for i, c := range items {
		pbItems[i] = couponToPB(c)
	}
	return &pb.ListCouponsRes{Items: pbItems, Total: total, Page: req.GetPage(), PageSize: req.GetPageSize()}, nil
}

func couponToPB(c *biz.Coupon) *pb.CouponInfo {
	return &pb.CouponInfo{
		Id: c.ID, Name: c.Name, Type: pb.CouponType(c.Type), Amount: c.Amount,
		MinAmount: c.MinAmount, GoodsId: c.GoodsID, Total: c.Total, Received: c.Received,
		ExpireDays: c.ExpireDays, PerUserLimit: c.PerUserLimit,
		StartTime: c.StartTime, EndTime: c.EndTime,
		CreatedAt: c.CreatedAt.UnixMilli(), UpdatedAt: c.UpdatedAt.UnixMilli(),
	}
}

// ============ UserCouponService ============

type UserCouponServiceService struct {
	pb.UnimplementedUserCouponServiceServer
	uc *biz.CouponUsecase
}

func NewUserCouponServiceService(uc *biz.CouponUsecase) *UserCouponServiceService {
	return &UserCouponServiceService{uc: uc}
}

func (s *UserCouponServiceService) Receive(ctx context.Context, req *pb.ReceiveCouponReq) (*pb.ReceiveCouponRes, error) {
	uc2, err := s.uc.Receive(ctx, req.GetUserId(), req.GetCouponId())
	if err != nil {
		return nil, err
	}
	return &pb.ReceiveCouponRes{Id: uc2.ID}, nil
}

func (s *UserCouponServiceService) Use(ctx context.Context, req *pb.UseCouponReq) (*pb.UseCouponRes, error) {
	return &pb.UseCouponRes{}, s.uc.Use(ctx, req.GetId(), req.GetOrderId())
}

func (s *UserCouponServiceService) ListUserCoupons(ctx context.Context, req *pb.ListUserCouponsReq) (*pb.ListUserCouponsRes, error) {
	items, total, err := s.uc.ListUserCoupons(ctx, &biz.UserCouponListFilter{
		UserID: req.GetUserId(), Status: biz.CouponStatus(req.GetStatus()),
		Page: req.GetPage(), PageSize: req.GetPageSize(),
	})
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.UserCouponInfo, len(items))
	for i, uc2 := range items {
		pbItems[i] = userCouponToPB(uc2)
	}
	return &pb.ListUserCouponsRes{Items: pbItems, Total: total, Page: req.GetPage(), PageSize: req.GetPageSize()}, nil
}

func (s *UserCouponServiceService) CountAvailable(ctx context.Context, req *pb.CountAvailableReq) (*pb.CountAvailableRes, error) {
	count, err := s.uc.CountAvailable(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &pb.CountAvailableRes{Count: count}, nil
}

func userCouponToPB(uc *biz.UserCoupon) *pb.UserCouponInfo {
	pb := &pb.UserCouponInfo{
		Id: uc.ID, UserId: uc.UserID, CouponId: uc.CouponID, CouponName: uc.CouponName,
		Amount: uc.Amount, MinAmount: uc.MinAmount, GoodsId: uc.GoodsID,
		Status: pb.CouponStatus(uc.Status), OrderId: uc.OrderID,
		ExpireAt: uc.ExpireAt.UnixMilli(), CreatedAt: uc.CreatedAt.UnixMilli(),
	}
	if uc.UsedAt != nil {
		pb.UsedAt = uc.UsedAt.UnixMilli()
	}
	return pb
}
