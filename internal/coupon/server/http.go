package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"; "github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/coupon/v1"; "shop/internal/coupon/service"
	"shop/internal/pkg/metrics"
)
func NewHTTPServer(couponSrv *service.CouponServiceService, userCouponSrv *service.UserCouponServiceService) *http.Server {
	s := http.NewServer(http.Address(":8007"), http.Middleware(recovery.Recovery(), metrics.HTTPMetrics(), validate.Validator(validatorFunc)), http.ResponseEncoder(responseEncode), http.ErrorEncoder(errEncode))
	v1.RegisterCouponServiceHTTPServer(s, couponSrv)
	v1.RegisterUserCouponServiceHTTPServer(s, userCouponSrv)
	return s
}
