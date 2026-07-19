package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/search/v1"; "shop/internal/search/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(srv *service.SearchServiceService) *http.Server {
	s := http.NewServer(http.Address(":8005"), http.Middleware(recovery.Recovery(), metrics.HTTPMetrics(), validate.Validator(validatorFunc)), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterSearchServiceHTTPServer(s, srv)
	return s
}
