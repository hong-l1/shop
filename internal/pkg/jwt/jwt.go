package jwt

import (
	"strings"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// Claims is the custom JWT claims stored in token and context.
type Claims struct {
	jwtv5.RegisteredClaims
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// GenerateToken creates a signed JWT token string.
func GenerateToken(userID int64, username, role, secret string, expireIn int64) (string, error) {
	now := time.Now()
	claims := &Claims{
		RegisteredClaims: jwtv5.RegisteredClaims{
			IssuedAt:  jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(time.Duration(expireIn) * time.Second)),
		},
		UserID:   userID,
		Username: username,
		Role:     role,
	}
	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken validates and parses a JWT token string.
func ParseToken(tokenString, secret string) (*Claims, error) {
	parsed, err := jwtv5.ParseWithClaims(tokenString, &Claims{}, func(token *jwtv5.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, kerrors.Unauthorized("JWT_AUTH", "unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, kerrors.Unauthorized("JWT_AUTH", err.Error())
	}
	if claims, ok := parsed.Claims.(*Claims); ok && parsed.Valid {
		return claims, nil
	}
	return nil, kerrors.Unauthorized("JWT_AUTH", "invalid token")
}

// ExtractToken extracts the Bearer token from an Authorization header.
func ExtractToken(authHeader string) string {
	parts := strings.Split(authHeader, " ")
	if len(parts) == 2 && parts[0] == "Bearer" {
		return parts[1]
	}
	return ""
}
