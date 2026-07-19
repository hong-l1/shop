package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/cart/v1"; "shop/internal/cart/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(srv *service.CartServiceService) *http.Server {
	s := http.NewServer(http.Address(":8006"), http.Middleware(recovery.Recovery(), metrics.HTTPMetrics(), validate.Validator(validatorFunc)), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterCartServiceHTTPServer(s, srv)
	return s
}
