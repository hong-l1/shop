package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/flashsale/v1"; "shop/internal/flashsale/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(srv *service.FlashSaleServiceService) *http.Server {
	s := http.NewServer(http.Address(":8008"), http.Middleware(recovery.Recovery(), metrics.HTTPMetrics(), validate.Validator(validatorFunc)), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterFlashSaleServiceHTTPServer(s, srv)
	return s
}
