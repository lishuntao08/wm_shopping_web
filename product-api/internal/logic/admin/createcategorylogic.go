// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"context"
	"fmt"
	"net/http"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCategoryLogic {
	return &CreateCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCategoryLogic) CreateCategory(req *types.CreateCategoryRequest) (resp *types.Category, err error) {
	if req.Name == "" {
		return nil, apperror.New(http.StatusBadRequest, "名称不能为空")
	}
	if req.Slug == "" {
		return nil, apperror.New(http.StatusBadRequest, "Slug 不能为空")
	}
	res, err := l.svcCtx.CategoryModel.Insert(l.ctx, &model.Category{
		Name:  req.Name,
		Slug:  req.Slug,
		Image: req.Image,
		Sort:  req.Sort,
	})
	if err != nil {
		return nil, fmt.Errorf("insert category: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	// 分类变更影响分类列表、首页与商品列表缓存
	l.svcCtx.Cache.DelPattern(l.ctx, "products:*")
	l.svcCtx.Cache.Del(l.ctx, "categories", "home")
	return converter.ToCategoryType(c), nil
}
