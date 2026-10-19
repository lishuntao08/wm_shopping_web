package public

import (
	"context"
	"database/sql"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SubmitContactLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmitContactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitContactLogic {
	return &SubmitContactLogic{logx.WithContext(ctx), ctx, svcCtx}
}

func (l *SubmitContactLogic) SubmitContact(req *types.ContactRequest) (*types.EmptyResponse, error) {
	if req.Email == "" || req.Message == "" {
		return nil, apperror.New(400, "email and message are required")
	}
	if _, err := l.svcCtx.ContactModel.Insert(l.ctx, &model.ContactMessage{
		Name:    req.Name,
		Email:   req.Email,
		Subject: req.Subject,
		Message: sql.NullString{String: req.Message, Valid: true},
	}); err != nil {
		return nil, err
	}
	_ = l.svcCtx.Notifier.Contact(req.Name, req.Email, req.Subject, req.Message)
	return &types.EmptyResponse{Ok: true}, nil
}
