package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/order/v1"; "shop/internal/order/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(srv *service.OrderServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9002"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterOrderServiceServer(s, srv)
	return s
}
