// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

type AdminAuthMiddleware struct {
	secret      string
	adminEmails []string
}

// NewAdminAuthMiddleware builds the admin guard. It validates the JWT issued by
// user-api (same AccessSecret) and only lets "admin" role (or an email in the
// configured allowlist) through.
func NewAdminAuthMiddleware(secret string, adminEmails []string) *AdminAuthMiddleware {
	return &AdminAuthMiddleware{secret: secret, adminEmails: adminEmails}
}

func (m *AdminAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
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
		email, _ := claims["email"].(string)
		role, _ := claims["role"].(string)
		if role != "admin" {
			isAdmin := false
			for _, e := range m.adminEmails {
				if e == email {
					isAdmin = true
					break
				}
			}
			if !isAdmin {
				writeJSON(w, http.StatusForbidden, map[string]string{"message": "forbidden"})
				return
			}
		}
		ctx := context.WithValue(r.Context(), "email", email)
		ctx = context.WithValue(ctx, "role", role)
		next(w, r.WithContext(ctx))
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
