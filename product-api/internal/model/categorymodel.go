package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CategoryModel = (*customCategoryModel)(nil)

type (
	// CategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCategoryModel.
	CategoryModel interface {
		categoryModel
		withSession(session sqlx.Session) CategoryModel
		FindAllSorted(ctx context.Context) ([]*Category, error)
	}

	customCategoryModel struct {
		*defaultCategoryModel
	}
)

// NewCategoryModel returns a model for the database table.
func NewCategoryModel(conn sqlx.SqlConn) CategoryModel {
	return &customCategoryModel{
		defaultCategoryModel: newCategoryModel(conn),
	}
}

func (m *customCategoryModel) withSession(session sqlx.Session) CategoryModel {
	return NewCategoryModel(sqlx.NewSqlConnFromSession(session))
}

// FindAllSorted returns all categories ordered for storefront display.
func (m *customCategoryModel) FindAllSorted(ctx context.Context) ([]*Category, error) {
	query := fmt.Sprintf("select %s from `category` order by `sort` asc, `id` asc", categoryRows)
	var list []*Category
	if err := m.conn.QueryRowsCtx(ctx, &list, query); err != nil {
		return nil, err
	}
	if list == nil {
		list = []*Category{}
	}
	return list, nil
}
