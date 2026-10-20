// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProductLogic {
	return &UpdateProductLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProductLogic) UpdateProduct(req *types.UpdateProductRequest) (resp *types.Product, err error) {
	p, err := l.svcCtx.ProductModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	if req.CategoryId != 0 {
		p.CategoryId = req.CategoryId
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Slug != "" {
		p.Slug = req.Slug
	}
	if req.Description != "" {
		p.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if req.Price > 0 {
		p.Price = req.Price
	}
	if req.Currency != "" {
		p.Currency = req.Currency
	}
	if req.Image != "" {
		p.Image = req.Image
	}
	if req.Gallery != nil {
		p.Gallery = sql.NullString{String: converter.GalleryToJSON(req.Gallery), Valid: len(req.Gallery) > 0}
	}
	if req.Video != "" {
		p.Video = req.Video
	}
	if req.Params != nil {
		p.Params = sql.NullString{String: converter.ParamsToJSON(req.Params), Valid: len(req.Params) > 0}
	}
	if req.Specs != nil {
		p.Specs = sql.NullString{String: converter.SpecsToJSON(req.Specs), Valid: len(req.Specs) > 0}
	}
	if req.DetailImages != nil {
		p.DetailImages = sql.NullString{String: converter.GalleryToJSON(req.DetailImages), Valid: len(req.DetailImages) > 0}
	}
	if req.DetailText != "" {
		p.DetailText = sql.NullString{String: req.DetailText, Valid: true}
	}
	if req.Stock != 0 {
		p.Stock = req.Stock
	}
	p.Featured = converter.BoolToInt(req.Featured)
	if err := l.svcCtx.ProductModel.Update(l.ctx, p); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	// 写后失效公共只读缓存（列表/首页/单品）
	l.svcCtx.Cache.DelPattern(l.ctx, "products:*")
	l.svcCtx.Cache.Del(l.ctx, "home", fmt.Sprintf("product:%d", req.Id))
	return converter.ToProductType(p), nil
}
