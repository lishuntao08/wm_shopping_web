package auth

import (
	"context"
	"encoding/json"

	"example.com/user-api/internal/apperror"
)

// UserID extracts the numeric userId claim placed in context by the go-zero JWT
// middleware. Adjust the context key if your go-zero version stores claims under
// a different key.
func UserID(ctx context.Context) (int64, error) {
	claim, ok := ctx.Value("userId").(json.Number)
	if !ok {
		return 0, apperror.ErrUnauthorized
	}
	id, err := claim.Int64()
	if err != nil || id <= 0 {
		return 0, apperror.ErrUnauthorized
	}
	return id, nil
}
