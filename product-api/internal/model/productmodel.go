package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ProductModel = (*customProductModel)(nil)

type (
	// ProductModel is an interface to be customized, add more methods here,
	// and implement the added methods in customProductModel.
	ProductModel interface {
		productModel
		withSession(session sqlx.Session) ProductModel
		FindPage(ctx context.Context, categoryId int64, keyword string, featured *bool, sort string, offset, limit int64) ([]*Product, int64, error)
	}

	customProductModel struct {
		*defaultProductModel
	}
)

// NewProductModel returns a model for the database table.
func NewProductModel(conn sqlx.SqlConn) ProductModel {
	return &customProductModel{
		defaultProductModel: newProductModel(conn),
	}
}

func (m *customProductModel) withSession(session sqlx.Session) ProductModel {
	return NewProductModel(sqlx.NewSqlConnFromSession(session))
}

// FindPage returns a filtered, sorted, paginated product list and the total count.
func (m *customProductModel) FindPage(ctx context.Context, categoryId int64, keyword string, featured *bool, sort string, offset, limit int64) ([]*Product, int64, error) {
	conds := []string{}
	args := []interface{}{}
	if categoryId > 0 {
		conds = append(conds, "`category_id` = ?")
		args = append(args, categoryId)
	}
	if keyword != "" {
		conds = append(conds, "`name` like ?")
		args = append(args, "%"+keyword+"%")
	}
	if featured != nil {
		v := int64(0)
		if *featured {
			v = 1
		}
		conds = append(conds, "`featured` = ?")
		args = append(args, v)
	}
	where := ""
	if len(conds) > 0 {
		where = " where " + strings.Join(conds, " and ")
	}
	order := " order by `id` desc"
	switch sort {
	case "price_asc":
		order = " order by `price` asc"
	case "price_desc":
		order = " order by `price` desc"
	}
	var total int64
	if err := m.conn.QueryRowCtx(ctx, &total, "select count(*) from `product`"+where, args...); err != nil {
		return nil, 0, err
	}
	listQuery := fmt.Sprintf("select %s from `product`%s%s limit ?, ?", productRows, where, order)
	listArgs := append(append([]interface{}{}, args...), offset, limit)
	var list []*Product
	if err := m.conn.QueryRowsCtx(ctx, &list, listQuery, listArgs...); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
