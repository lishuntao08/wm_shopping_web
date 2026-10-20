// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
	return &CreateProductLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateProductLogic) CreateProduct(req *types.CreateProductRequest) (resp *types.Product, err error) {
	if req.Name == "" {
		return nil, apperror.New(http.StatusBadRequest, "商品名称不能为空")
	}
	if req.Slug == "" {
		return nil, apperror.New(http.StatusBadRequest, "Slug 不能为空")
	}
	if req.Price <= 0 {
		return nil, apperror.New(http.StatusBadRequest, "价格必须大于 0")
	}
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}
	res, err := l.svcCtx.ProductModel.Insert(l.ctx, &model.Product{
		CategoryId:   req.CategoryId,
		Name:         req.Name,
		Slug:         req.Slug,
		Description:  sql.NullString{String: req.Description, Valid: req.Description != ""},
		Price:        req.Price,
		Currency:     currency,
		Image:        req.Image,
		Gallery:      sql.NullString{String: converter.GalleryToJSON(req.Gallery), Valid: len(req.Gallery) > 0},
		Video:        req.Video,
		Params:       sql.NullString{String: converter.ParamsToJSON(req.Params), Valid: len(req.Params) > 0},
		Specs:        sql.NullString{String: converter.SpecsToJSON(req.Specs), Valid: len(req.Specs) > 0},
		DetailImages: sql.NullString{String: converter.GalleryToJSON(req.DetailImages), Valid: len(req.DetailImages) > 0},
		DetailText:   sql.NullString{String: req.DetailText, Valid: req.DetailText != ""},
		Stock:        req.Stock,
		Featured:     converter.BoolToInt(req.Featured),
	})
	if err != nil {
		return nil, fmt.Errorf("insert product: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}
	p, err := l.svcCtx.ProductModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	// 写后失效公共只读缓存（列表/首页/单品）
	l.svcCtx.Cache.DelPattern(l.ctx, "products:*")
	l.svcCtx.Cache.Del(l.ctx, "home", fmt.Sprintf("product:%d", id))
	return converter.ToProductType(p), nil
}
