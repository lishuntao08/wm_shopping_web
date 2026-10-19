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

	"golang.org/x/crypto/bcrypt"
	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.UserResponse, err error) {
	if err := l.svcCtx.Validator.StructCtx(l.ctx, req); err != nil {
		return nil, apperror.ValidationError(err)
	}
	// 邮箱已存在则拒绝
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
	return &types.UserResponse{Id: id, Email: req.Email, Name: req.Name}, nil
}
