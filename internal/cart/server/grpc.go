package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/cart/v1"; "shop/internal/cart/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(srv *service.CartServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9006"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterCartServiceServer(s, srv)
	return s
}
