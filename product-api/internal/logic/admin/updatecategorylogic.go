// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"context"
	"errors"
	"fmt"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCategoryLogic {
	return &UpdateCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCategoryLogic) UpdateCategory(req *types.UpdateCategoryRequest) (resp *types.Category, err error) {
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("get category: %w", err)
	}
	if req.Name != "" {
		c.Name = req.Name
	}
	if req.Slug != "" {
		c.Slug = req.Slug
	}
	if req.Image != "" {
		c.Image = req.Image
	}
	if req.Sort != 0 {
		c.Sort = req.Sort
	}
	if err := l.svcCtx.CategoryModel.Update(l.ctx, c); err != nil {
		return nil, fmt.Errorf("update category: %w", err)
	}
	// 分类变更影响分类列表、首页与商品列表缓存
	l.svcCtx.Cache.DelPattern(l.ctx, "products:*")
	l.svcCtx.Cache.Del(l.ctx, "categories", "home")
	return converter.ToCategoryType(c), nil
}
