package server

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/protobuf/proto"
)

func validatorFunc(req any) error {
	if msg, ok := req.(proto.Message); ok {
		if err := fieldbehavior.ValidateRequiredFields(msg); err != nil {
			return err
		}
	}
	return nil
}

// JWTAuth returns a JWT middleware that extracts user_id from the Bearer token.
func JWTAuth() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, errors.Unauthorized("JWT_MISSING", "missing transport context")
			}

			authHeader := tr.RequestHeader().Get("Authorization")
			if authHeader == "" {
				return nil, errors.Unauthorized("JWT_MISSING", "missing token")
			}

			const prefix = "Bearer "
			if len(authHeader) < len(prefix) || !strings.EqualFold(authHeader[:len(prefix)], prefix) {
				return nil, errors.Unauthorized("JWT_MALFORMED", "malformed authorization header")
			}

			claims, err := parseToken(authHeader[len(prefix):])
			if err != nil {
				return nil, err
			}

			ctx = context.WithValue(ctx, userIDKey, claims.UserID)
			return handler(ctx, req)
		}
	}
}

type userIDKeyType string

const userIDKey userIDKeyType = "user_id"

// Claims is the custom JWT claims.
type Claims struct {
	jwtv5.RegisteredClaims
	UserID int64 `json:"user_id"`
}

func parseToken(rawToken string) (*Claims, error) {
	parsed, err := jwtv5.ParseWithClaims(rawToken, &Claims{}, func(t *jwtv5.Token) (any, error) {
		if _, ok := t.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, errors.Unauthorized("JWT_AUTH", "unexpected signing method")
		}
		return []byte("my-secret-key"), nil // TODO: inject config
	})
	if err != nil {
		return nil, errors.Unauthorized("JWT_AUTH", err.Error())
	}

	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.Unauthorized("JWT_AUTH", "invalid token")
	}
	return claims, nil
}
