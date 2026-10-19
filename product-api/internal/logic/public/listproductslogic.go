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

type ListProductsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListProductsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListProductsLogic {
	return &ListProductsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListProductsLogic) ListProducts(req *types.ListProductsRequest) (resp *types.ListProductsResponse, err error) {
	page := req.Page
	if page < 1 {
		page = 1
	}

	// 缓存旁路：key 由全部查询参数确定；命中直接返回，绕开 DB
	cacheKey := fmt.Sprintf("products|p%d|c%d|k%s|s%s|f%v", page, req.CategoryId, req.Keyword, req.Sort, req.Featured)
	if hit, _ := l.svcCtx.Cache.GetJSON(l.ctx, cacheKey, &resp); hit {
		return resp, nil
	}

	const pageSize = 12
	offset := (page - 1) * pageSize

	// 仅在显式请求 featured=true 时过滤“精选”，避免默认把非精选过滤掉
	var featuredFilter *bool
	if req.Featured {
		t := true
		featuredFilter = &t
	}

	list, total, err := l.svcCtx.ProductModel.FindPage(l.ctx, req.CategoryId, req.Keyword, featuredFilter, req.Sort, offset, pageSize)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	products := make([]*types.Product, 0, len(list))
	for _, p := range list {
		products = append(products, converter.ToProductType(p))
	}
	resp = &types.ListProductsResponse{Total: total, Page: page, Products: products}
	// 列表缓存 TTL 较短（60s），写操作后也会批量失效，保证最终一致
	l.svcCtx.Cache.SetJSON(l.ctx, cacheKey, resp, time.Minute)
	return resp, nil
}
