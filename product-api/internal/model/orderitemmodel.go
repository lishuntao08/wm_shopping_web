package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrderItemModel = (*customOrderItemModel)(nil)

type (
	// OrderItemModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderItemModel.
	OrderItemModel interface {
		orderItemModel
		withSession(session sqlx.Session) OrderItemModel
		FindByOrderId(ctx context.Context, orderId int64) ([]*OrderItem, error)
	}

	customOrderItemModel struct {
		*defaultOrderItemModel
	}
)

// NewOrderItemModel returns a model for the database table.
func NewOrderItemModel(conn sqlx.SqlConn) OrderItemModel {
	return &customOrderItemModel{
		defaultOrderItemModel: newOrderItemModel(conn),
	}
}

func (m *customOrderItemModel) withSession(session sqlx.Session) OrderItemModel {
	return NewOrderItemModel(sqlx.NewSqlConnFromSession(session))
}

// FindByOrderId returns the items of an order.
func (m *customOrderItemModel) FindByOrderId(ctx context.Context, orderId int64) ([]*OrderItem, error) {
	query := fmt.Sprintf("select %s from %s where `order_id` = ? order by `id` asc", orderItemRows, m.table)
	var list []*OrderItem
	if err := m.conn.QueryRowsCtx(ctx, &list, query, orderId); err != nil {
		return nil, err
	}
	return list, nil
}
