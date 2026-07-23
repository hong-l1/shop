package server

import (
	"context"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"shop/internal/pkg/jwt"
	"shop/internal/user/conf"
)

// JWTAuth returns a kratos v3 compatible JWT middleware that validates the Bearer token.
func JWTAuth(auth *conf.Auth) middleware.Middleware {
	secret := auth.GetJwt().GetSecret()
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, status.Errorf(codes.Unauthenticated, "missing or invalid token")
			}
			authHeader := tr.RequestHeader().Get("authorization")
			if authHeader == "" {
				return nil, status.Errorf(codes.Unauthenticated, "missing or invalid token")
			}
			claims, err := jwt.ParseToken(jwt.ExtractToken(authHeader), secret)
			if err != nil {
				return nil, err
			}
			ctx = context.WithValue(ctx, "user_id", claims.UserID)
			ctx = context.WithValue(ctx, "user_name", claims.Username)
			ctx = context.WithValue(ctx, "role", claims.Role)
			return handler(ctx, req)
		}
	}
}
