package user

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"example.com/user-api/internal/apperror"
	"example.com/user-api/internal/model"
	"example.com/user-api/internal/svc"
	"example.com/user-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type CreateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateUserLogic) CreateUser(req *types.CreateUserRequest) (resp *types.UserResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ValidationError(err)
	}
	if _, e := l.svcCtx.UserModel.FindOneByEmail(l.ctx, req.Email); e == nil {
		return nil, apperror.New(http.StatusBadRequest, "该邮箱已被注册")
	} else if !errors.Is(e, model.ErrNotFound) {
		return nil, fmt.Errorf("check email: %w", e)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	res, err := l.svcCtx.UserModel.Insert(l.ctx, &model.User{
		Email:    req.Email,
		Name:     req.Name,
		Password: string(hashed),
	})
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}
	// 失效用户列表缓存（新增用户后列表会变）
	l.svcCtx.Cache.DelPattern(l.ctx, "users:list:*")
	return &types.UserResponse{Id: id, Email: req.Email, Name: req.Name}, nil
}
