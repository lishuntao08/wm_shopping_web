package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/user-api/internal/apperror"
	"example.com/user-api/internal/auth"
	"example.com/user-api/internal/model"
	"example.com/user-api/internal/svc"
	"example.com/user-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser(req *types.GetUserRequest) (resp *types.UserResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ErrInvalidInput
	}
	// 要求已登录（JWT 有效），否则拒绝
	if _, err := auth.UserID(l.ctx); err != nil {
		return nil, err
	}
	cacheKey := fmt.Sprintf("user:%d", req.Id)
	var cached types.UserResponse
	if hit, _ := l.svcCtx.Cache.GetJSON(l.ctx, cacheKey, &cached); hit {
		return &cached, nil
	}
	user, err := l.svcCtx.UserModel.FindOne(l.ctx, req.Id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	resp = &types.UserResponse{Id: user.Id, Email: user.Email, Name: user.Name}
	l.svcCtx.Cache.SetJSON(l.ctx, cacheKey, resp, 5*time.Minute)
	return resp, nil
}
