package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CartItemModel = (*customCartItemModel)(nil)

type (
	// CartItemModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCartItemModel.
	CartItemModel interface {
		cartItemModel
		withSession(session sqlx.Session) CartItemModel
		FindByUser(ctx context.Context, userId int64) ([]*CartItem, error)
		DeleteByUser(ctx context.Context, userId int64) error
	}

	customCartItemModel struct {
		*defaultCartItemModel
	}
)

// NewCartItemModel returns a model for the database table.
func NewCartItemModel(conn sqlx.SqlConn) CartItemModel {
	return &customCartItemModel{
		defaultCartItemModel: newCartItemModel(conn),
	}
}

func (m *customCartItemModel) withSession(session sqlx.Session) CartItemModel {
	return NewCartItemModel(sqlx.NewSqlConnFromSession(session))
}

// FindByUser returns all cart lines for a user, newest first.
func (m *customCartItemModel) FindByUser(ctx context.Context, userId int64) ([]*CartItem, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `id` desc", cartItemRows, m.table)
	var list []*CartItem
	if err := m.conn.QueryRowsCtx(ctx, &list, query, userId); err != nil {
		return nil, err
	}
	return list, nil
}

// DeleteByUser clears a user's cart.
func (m *customCartItemModel) DeleteByUser(ctx context.Context, userId int64) error {
	query := fmt.Sprintf("delete from %s where `user_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, userId)
	return err
}
