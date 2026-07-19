package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/flashsale/v1"; "shop/internal/flashsale/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(srv *service.FlashSaleServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9008"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterFlashSaleServiceServer(s, srv)
	return s
}
