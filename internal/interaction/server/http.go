package server

import (
	"context"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/interaction/v1"
	"shop/internal/interaction/service"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(srv *service.InteractionServiceService) *http.Server {
	var opts = []http.ServerOption{
		http.Address(":8002"),
		http.Middleware(
			recovery.Recovery(),
			selector.Server(JWTAuth()).
				Match(func(ctx context.Context, operation string) bool {
					return true
				}).Build(),
			validate.Validator(validatorFunc),
		),
	}
	opts = append(opts, http.ResponseEncoder(responseEncode))
	opts = append(opts, http.ErrorEncoder(errEncode))
	s := http.NewServer(opts...)
	v1.RegisterInteractionServiceHTTPServer(s, srv)
	return s
}
