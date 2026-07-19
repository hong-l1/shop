package server

import (
	"context"
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/middleware/validate"; "github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/goods/v1"; "shop/internal/goods/conf"; "shop/internal/goods/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(auth *conf.Auth, srv *service.GoodsServiceService) *http.Server {
	s := http.NewServer(http.Address(":8003"), http.Middleware(
		recovery.Recovery(), metrics.HTTPMetrics(),
		selector.Server(JWTAuth(auth)).Match(func(ctx context.Context, operation string) bool { return isAdminOperation(operation) }).Build(),
		selector.Server(AdminOnly()).Match(func(ctx context.Context, operation string) bool { return isAdminOperation(operation) }).Build(),
		validate.Validator(validatorFunc),
	), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterGoodsServiceHTTPServer(s, srv)
	return s
}
