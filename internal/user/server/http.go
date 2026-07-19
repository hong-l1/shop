package server

import (
	"context"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "shop/api/user/v1"
	"shop/internal/user/conf"
	"shop/internal/user/service"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, auth *conf.Auth, user *service.UserServiceService) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			selector.Server(JWTAuth(auth)).
				Match(func(ctx context.Context, operation string) bool {
					// true = 需要 JWT 校验, false = 跳过
					switch operation {
					case "/user.v1.UserService/Login",
						"/user.v1.UserService/UserRegister":
						return false
					default:
						return true
					}
				}).Build(),
			validate.Validator(validatorFunc),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}
	opts = append(opts, http.ResponseEncoder(responseEncode))
	opts = append(opts, http.ErrorEncoder(errEncode))
	srv := http.NewServer(opts...)
	v1.RegisterUserServiceHTTPServer(srv, user)
	return srv
}
