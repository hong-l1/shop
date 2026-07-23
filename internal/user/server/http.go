package server

import (
	"context"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/logging"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	v1 "shop/api/user/v1"
	"shop/internal/pkg/jwt"
	"shop/internal/user/conf"
	"shop/internal/user/service"

	"github.com/go-kratos/kratos/contrib/otel/v3/metrics"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, auth *conf.Auth, logger *slog.Logger, user *service.UserServiceService) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			tracing.Server(),
			metrics.Server(),
			recovery.Recovery(),
			logging.Server(logger),
			ratelimit.Server(),
			selector.Server(JWTAuth(auth)).
				Match(func(ctx context.Context, operation string) bool {
					switch operation {
					case "/user.v1.UserService/Login",
						"/user.v1.UserService/UserRegister",
						"/user.v1.UserService/AdminRegister":
						return false
					default:
						return true
					}
				}).Build(),
			selector.Server(AdminRegisterGuard(auth, user)).
				Match(func(ctx context.Context, operation string) bool {
					return operation == "/user.v1.UserService/AdminRegister"
				}).Build(),
			validate.Validator(),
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

// AdminRegisterGuard ...
func AdminRegisterGuard(auth *conf.Auth, user *service.UserServiceService) middleware.Middleware {
	secret := auth.GetJwt().GetSecret()
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			hasAdmin, err := user.HasAdmin(ctx)
			if err != nil {
				return nil, status.Errorf(codes.Internal, "failed to check admin existence")
			}
			if !hasAdmin {
				return handler(ctx, req)
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, status.Errorf(codes.Unauthenticated, "missing transport context")
			}
			authHeader := tr.RequestHeader().Get("authorization")
			if authHeader == "" {
				return nil, status.Errorf(codes.Unauthenticated, "missing authorization header")
			}
			claims, err := jwt.ParseToken(jwt.ExtractToken(authHeader), secret)
			if err != nil {
				return nil, err
			}
			if claims.Role != "admin" {
				return nil, status.Errorf(codes.PermissionDenied, "admin role required")
			}
			ctx = context.WithValue(ctx, "user_id", claims.UserID)
			ctx = context.WithValue(ctx, "user_name", claims.Username)
			ctx = context.WithValue(ctx, "role", claims.Role)
			return handler(ctx, req)
		}
	}
}
