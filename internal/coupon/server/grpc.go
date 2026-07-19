package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/coupon/v1"; "shop/internal/coupon/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(couponSrv *service.CouponServiceService, userCouponSrv *service.UserCouponServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9007"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterCouponServiceServer(s, couponSrv)
	v1.RegisterUserCouponServiceServer(s, userCouponSrv)
	return s
}
