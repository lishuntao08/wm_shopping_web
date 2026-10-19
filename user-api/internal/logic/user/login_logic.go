package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/user-api/internal/apperror"
	"example.com/user-api/internal/model"
	"example.com/user-api/internal/svc"
	"example.com/user-api/internal/types"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ValidationError(err)
	}
	user, err := l.svcCtx.UserModel.FindOneByEmail(l.ctx, req.Email)
	if errors.Is(err, model.ErrNotFound) {
		return nil, apperror.ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return nil, apperror.ErrUnauthorized
	}
	token, err := l.signToken(user)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}
	return &types.LoginResponse{Token: token}, nil
}

func (l *LoginLogic) signToken(user *model.User) (string, error) {
	expire := time.Duration(l.svcCtx.Config.Auth.AccessExpire) * time.Second
	role := "user"
	for _, e := range l.svcCtx.Config.Auth.AdminEmails {
		if e == user.Email {
			role = "admin"
			break
		}
	}
	claims := jwt.MapClaims{
		"userId": user.Id,
		"email":  user.Email,
		"role":   role,
		"exp":    time.Now().Add(expire).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
}
