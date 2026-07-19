package server

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/goods/v1"
	"shop/internal/goods/conf"
	"shop/internal/goods/service"
	"shop/internal/pkg/metrics"
)

func NewGRPCServer(auth *conf.Auth, srv *service.GoodsServiceService) *grpc.Server {
	s := grpc.NewServer(grpc.Address(":9003"), grpc.Middleware(
		recovery.Recovery(),
		metrics.GRPCMetrics(),
		selector.Server(JWTAuth(auth)).Match(func(ctx context.Context, operation string) bool { return isAdminOperation(operation) }).Build(),
		selector.Server(AdminOnly()).Match(func(ctx context.Context, operation string) bool { return isAdminOperation(operation) }).Build(),
		validate.Validator(validatorFunc),
	))
	v1.RegisterGoodsServiceServer(s, srv)
	return s
}
func isAdminOperation(op string) bool { return strings.HasPrefix(op, "/goods.v1.GoodsService/Create") || strings.HasPrefix(op, "/goods.v1.GoodsService/Update") || strings.HasPrefix(op, "/goods.v1.GoodsService/Delete") }
