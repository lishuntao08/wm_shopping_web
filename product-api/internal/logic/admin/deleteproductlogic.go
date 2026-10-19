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

type DeleteProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteProductLogic {
	return &DeleteProductLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteProductLogic) DeleteProduct(req *types.DeleteProductRequest) (resp *types.Product, err error) {
	p, err := l.svcCtx.ProductModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	if err := l.svcCtx.ProductModel.Delete(l.ctx, req.Id); err != nil {
		return nil, fmt.Errorf("delete product: %w", err)
	}
	// 写后失效公共只读缓存（列表/首页/单品）
	l.svcCtx.Cache.DelPattern(l.ctx, "products:*")
	l.svcCtx.Cache.Del(l.ctx, "home", fmt.Sprintf("product:%d", req.Id))
	return converter.ToProductType(p), nil
}
