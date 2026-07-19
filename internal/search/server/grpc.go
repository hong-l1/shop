package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/search/v1"; "shop/internal/search/service"
	"shop/internal/pkg/metrics"
)
func NewGRPCServer(srv *service.SearchServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9005"), grpc.Middleware(recovery.Recovery(), metrics.GRPCMetrics(), validate.Validator(validatorFunc)))
	v1.RegisterSearchServiceServer(s, srv)
	return s
}
