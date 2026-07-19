package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/aftersale/v1"; "shop/internal/aftersale/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(srv *service.AftersaleServiceService) *http.Server {
	s := http.NewServer(http.Address(":8009"), http.Middleware(recovery.Recovery(), metrics.HTTPMetrics(), validate.Validator(validatorFunc)), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterAftersaleServiceHTTPServer(s, srv)
	return s
}
