// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package public

import (
	"context"
	"fmt"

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
	return &types.ListProductsResponse{Total: total, Page: page, Products: products}, nil
}
