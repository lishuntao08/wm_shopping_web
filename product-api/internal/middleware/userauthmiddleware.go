package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

// UserAuthMiddleware validates the JWT issued by user-api (same AccessSecret)
// and injects the caller identity (userId/email/role) into the request context.
// Any logged-in user passes — use this for cart/order/inquiry endpoints.
type UserAuthMiddleware struct {
	secret string
}

func NewUserAuthMiddleware(secret string) *UserAuthMiddleware {
	return &UserAuthMiddleware{secret: secret}
}

func (m *UserAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(m.secret), nil
		})
		if err != nil || !token.Valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
			return
		}
		userId, _ := claims["userId"].(float64)
		email, _ := claims["email"].(string)
		role, _ := claims["role"].(string)
		ctx := r.Context()
		ctx = context.WithValue(ctx, "userId", int64(userId))
		ctx = context.WithValue(ctx, "email", email)
		ctx = context.WithValue(ctx, "role", role)
		next(w, r.WithContext(ctx))
	}
}
