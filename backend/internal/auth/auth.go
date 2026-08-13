package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

// Claims, Supabase Auth'ten gelen JWT'nin içindeki standart alanlar.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// VerifyHS256, Supabase JWT secret ile imzalanmış token'ı doğrular ve user id döner.
func VerifyHS256(tokenString, secret string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("beklenmeyen imza algoritması")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return "", errors.New("geçersiz token")
	}

	sub := claims.Subject
	if strings.HasPrefix(sub, "subject=") {
		sub = strings.TrimPrefix(sub, "subject=")
	}
	return sub, nil
}

// WithUserID, doğrulanmış kullanıcı id'sini context'e ekler.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserID, context'ten kullanıcı id'sini okur.
func UserID(ctx context.Context) string {
	if v, ok := ctx.Value(userIDKey).(string); ok {
		return v
	}
	return ""
}
