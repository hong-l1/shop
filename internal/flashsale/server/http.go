package server

import (
	"github.com/go-kratos/kratos/contrib/otel/v3/metrics"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/flashsale/v1"
	"shop/internal/flashsale/service"
)

// NewHTTPServer creates the HTTP server with circuit breaker, rate limiter,
// tracing, and validation middleware.
func NewHTTPServer(srv *service.FlashSaleServiceService) *http.Server {
	limiter := NewLocalLimiter(WithRate(5000)) // 5000 req/s global limit
	s := http.NewServer(
		http.Address(":8008"),
		http.Middleware(
			tracing.Server(),
			metrics.Server(),                                 // 熔断：连续失败达到阈值自动断开
			ratelimit.Server(ratelimit.WithLimiter(limiter)), // 限流：5000 req/s
			recovery.Recovery(),
			validate.Validator(validatorFunc)),
		http.ResponseEncoder(responseEncode),
		http.ErrorEncoder(errEncode))
	v1.RegisterFlashSaleServiceHTTPServer(s, srv)
	return s
}
