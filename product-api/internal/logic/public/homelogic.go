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

type HomeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHomeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HomeLogic {
	return &HomeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HomeLogic) Home() (resp *types.HomeResponse, err error) {
	const cacheKey = "home"
	if hit, _ := l.svcCtx.Cache.GetJSON(l.ctx, cacheKey, &resp); hit {
		return resp, nil
	}
	cats, err := l.svcCtx.CategoryModel.FindAllSorted(l.ctx)
	if err != nil {
		return nil, fmt.Errorf("home categories: %w", err)
	}
	categoryTypes := make([]*types.Category, 0, len(cats))
	for _, c := range cats {
		categoryTypes = append(categoryTypes, converter.ToCategoryType(c))
	}

	// 精选商品：featured=1，最多 8 个
	ft := true
	featured, _, err := l.svcCtx.ProductModel.FindPage(l.ctx, 0, "", &ft, "new", 0, 8)
	if err != nil {
		return nil, fmt.Errorf("home featured: %w", err)
	}
	featuredTypes := make([]*types.Product, 0, len(featured))
	for _, p := range featured {
		featuredTypes = append(featuredTypes, converter.ToProductType(p))
	}

	// 新品：最新 8 个
	newArr, _, err := l.svcCtx.ProductModel.FindPage(l.ctx, 0, "", nil, "new", 0, 8)
	if err != nil {
		return nil, fmt.Errorf("home new arrivals: %w", err)
	}
	newTypes := make([]*types.Product, 0, len(newArr))
	for _, p := range newArr {
		newTypes = append(newTypes, converter.ToProductType(p))
	}

	resp = &types.HomeResponse{
		Banner:      l.svcCtx.Config.Banner,
		Categories:  categoryTypes,
		Featured:    featuredTypes,
		NewArrivals: newTypes,
	}
	l.svcCtx.Cache.SetJSON(l.ctx, cacheKey, resp, 2*time.Minute)
	return resp, nil
}
