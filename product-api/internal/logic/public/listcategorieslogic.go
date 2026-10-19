// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package public

import (
	"context"
	"fmt"
	"time"

	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCategoriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCategoriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCategoriesLogic {
	return &ListCategoriesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCategoriesLogic) ListCategories() (resp *types.ListCategoriesResponse, err error) {
	const cacheKey = "categories"
	if hit, _ := l.svcCtx.Cache.GetJSON(l.ctx, cacheKey, &resp); hit {
		return resp, nil
	}
	list, err := l.svcCtx.CategoryModel.FindAllSorted(l.ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	cats := make([]*types.Category, 0, len(list))
	for _, c := range list {
		cats = append(cats, converter.ToCategoryType(c))
	}
	resp = &types.ListCategoriesResponse{Categories: cats}
	l.svcCtx.Cache.SetJSON(l.ctx, cacheKey, resp, 5*time.Minute)
	return resp, nil
}
