package server

import (
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/flashsale/v1"
	"shop/internal/flashsale/service"
	"shop/internal/pkg/metrics"
)

// NewGRPCServer creates the gRPC server with circuit breaker, rate limiter,
// metrics, and validation middleware.
func NewGRPCServer(srv *service.FlashSaleServiceService) *grpc.Server {
	cb := DefaultCircuitBreaker()
	limiter := NewLocalLimiter(WithRate(5000))

	s := grpc.NewServer(
		grpc.Address(":9008"),
		grpc.Middleware(
			recovery.Recovery(),
			metrics.GRPCMetrics(),
			cb.Middleware(),                            // 熔断
			ratelimit.Server(ratelimit.WithLimiter(limiter)), // 限流
			validate.Validator(validatorFunc),
		))
	v1.RegisterFlashSaleServiceServer(s, srv)
	return s
}
