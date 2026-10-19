package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InquiryItemModel = (*customInquiryItemModel)(nil)

type (
	// InquiryItemModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInquiryItemModel.
	InquiryItemModel interface {
		inquiryItemModel
		withSession(session sqlx.Session) InquiryItemModel
		FindByInquiryId(ctx context.Context, inquiryId int64) ([]*InquiryItem, error)
	}

	customInquiryItemModel struct {
		*defaultInquiryItemModel
	}
)

// NewInquiryItemModel returns a model for the database table.
func NewInquiryItemModel(conn sqlx.SqlConn) InquiryItemModel {
	return &customInquiryItemModel{
		defaultInquiryItemModel: newInquiryItemModel(conn),
	}
}

func (m *customInquiryItemModel) withSession(session sqlx.Session) InquiryItemModel {
	return NewInquiryItemModel(sqlx.NewSqlConnFromSession(session))
}

// FindByInquiryId returns the items of an inquiry.
func (m *customInquiryItemModel) FindByInquiryId(ctx context.Context, inquiryId int64) ([]*InquiryItem, error) {
	query := fmt.Sprintf("select %s from %s where `inquiry_id` = ? order by `id` asc", inquiryItemRows, m.table)
	var list []*InquiryItem
	if err := m.conn.QueryRowsCtx(ctx, &list, query, inquiryId); err != nil {
		return nil, err
	}
	return list, nil
}
