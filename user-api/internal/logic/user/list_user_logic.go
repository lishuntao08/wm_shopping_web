package user

import (
	"context"
	"fmt"
	"time"

	"example.com/user-api/internal/apperror"
	"example.com/user-api/internal/svc"
	"example.com/user-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserLogic {
	return &ListUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

const userPageSize = 20

func (l *ListUserLogic) ListUser(req *types.ListUserRequest) (resp *types.ListUserResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ErrInvalidInput
	}
	page := req.Page
	if page < 1 {
		page = 1
	}
	cacheKey := fmt.Sprintf("users:list:%d", page)

	// 读缓存：命中直接返回，避免打到 DB
	var cached types.ListUserResponse
	if hit, _ := l.svcCtx.Cache.GetJSON(l.ctx, cacheKey, &cached); hit {
		return &cached, nil
	}

	total, err := l.svcCtx.UserModel.Count(l.ctx)
	if err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}
	users, err := l.svcCtx.UserModel.List(l.ctx, userPageSize, (page-1)*userPageSize)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	resp = &types.ListUserResponse{Total: total}
	for _, u := range users {
		resp.Users = append(resp.Users, &types.UserResponse{
			Id:    u.Id,
			Email: u.Email,
			Name:  u.Name,
		})
	}
	// 回写缓存（5 分钟 TTL；用户列表变更频率低，命中即可显著降 DB 压力）
	l.svcCtx.Cache.SetJSON(l.ctx, cacheKey, resp, 5*time.Minute)
	return resp, nil
}
