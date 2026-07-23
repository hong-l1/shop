package server

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"shop/internal/goods/conf"
)

// Claims is the custom JWT claims stored in context.
type Claims struct {
	jwtv5.RegisteredClaims
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// JWTAuth returns a kratos v3 compatible JWT middleware that validates the Bearer token.
func JWTAuth(auth *conf.Auth) middleware.Middleware {
	secret := auth.GetJwt().GetSecret()
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, status.Errorf(codes.Unauthenticated, "missing transport context")
			}
			authHeader := tr.RequestHeader().Get("authorization")
			if authHeader == "" {
				return nil, status.Errorf(codes.Unauthenticated, "missing authorization header")
			}
			strArr := strings.Split(authHeader, " ")
			if len(strArr) != 2 || strArr[0] != "Bearer" {
				return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
			}
			claims, err := parseToken(strArr[1], secret)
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

// AdminOnly is a middleware that checks if the user has admin role.
func AdminOnly() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			role, _ := ctx.Value("role").(string)
			if role != "admin" {
				return nil, errors.Forbidden("FORBIDDEN", "admin role required")
			}
			return handler(ctx, req)
		}
	}
}

func validatorFunc(req any) error {
	if msg, ok := req.(proto.Message); ok {
		if err := fieldbehavior.ValidateRequiredFields(msg); err != nil {
			return err
		}
	}
	return nil
}

func parseToken(token, secret string) (*Claims, error) {
	claim, err := jwtv5.ParseWithClaims(token, &Claims{}, func(token *jwtv5.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, errors.Unauthorized("JWT_AUTH", "unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, errors.Unauthorized("JWT_AUTH", err.Error())
	}

	if claims, ok := claim.Claims.(*Claims); ok && claim.Valid {
		return claims, nil
	}

	return nil, errors.Unauthorized("JWT_AUTH", "invalid token")
}
