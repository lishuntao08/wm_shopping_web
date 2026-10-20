package user

import (
	"context"
	"errors"
	"fmt"

	"example.com/user-api/internal/apperror"
	"example.com/user-api/internal/model"
	"example.com/user-api/internal/svc"
	"example.com/user-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserRequest) (resp *types.UserResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ErrInvalidInput
	}
	user, err := l.svcCtx.UserModel.FindOne(l.ctx, req.Id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	user.Name = req.Name
	if err := l.svcCtx.UserModel.Update(l.ctx, user); err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	// 失效该用户详情与列表缓存
	l.svcCtx.Cache.DelPattern(l.ctx, "users:list:*")
	l.svcCtx.Cache.Del(l.ctx, fmt.Sprintf("user:%d", user.Id))
	return &types.UserResponse{Id: user.Id, Email: user.Email, Name: user.Name}, nil
}
