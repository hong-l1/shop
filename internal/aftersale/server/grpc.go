package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/aftersale/v1"; "shop/internal/aftersale/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(srv *service.AftersaleServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9009"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterAftersaleServiceServer(s, srv)
	return s
}
