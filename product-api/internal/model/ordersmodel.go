package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrdersModel = (*customOrdersModel)(nil)

type (
	// OrdersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrdersModel.
	OrdersModel interface {
		ordersModel
		withSession(session sqlx.Session) OrdersModel
		FindByUser(ctx context.Context, userId int64) ([]*Orders, error)
		CreateWithItems(ctx context.Context, data *Orders, items []*OrderItem) error
	}

	customOrdersModel struct {
		*defaultOrdersModel
	}
)

// NewOrdersModel returns a model for the database table.
func NewOrdersModel(conn sqlx.SqlConn) OrdersModel {
	return &customOrdersModel{
		defaultOrdersModel: newOrdersModel(conn),
	}
}

func (m *customOrdersModel) withSession(session sqlx.Session) OrdersModel {
	return NewOrdersModel(sqlx.NewSqlConnFromSession(session))
}

// FindByUser returns a user's orders, newest first.
func (m *customOrdersModel) FindByUser(ctx context.Context, userId int64) ([]*Orders, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `id` desc", ordersRows, m.table)
	var list []*Orders
	if err := m.conn.QueryRowsCtx(ctx, &list, query, userId); err != nil {
		return nil, err
	}
	return list, nil
}

// CreateWithItems persists the order and its items atomically.
func (m *customOrdersModel) CreateWithItems(ctx context.Context, data *Orders, items []*OrderItem) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("insert into %s (`order_no`,`user_id`,`status`,`total_amount`,`currency`,`contact_name`,`contact_email`,`shipping_address`,`payment_provider`) values (?,?,?,?,?,?,?,?,?)", m.table),
			data.OrderNo, data.UserId, data.Status, data.TotalAmount, data.Currency,
			data.ContactName, data.ContactEmail, data.ShippingAddress, data.PaymentProvider)
		if err != nil {
			return err
		}
		orderId, err := res.LastInsertId()
		if err != nil {
			return err
		}
		data.Id = orderId
		for _, it := range items {
			if _, err := session.ExecCtx(ctx,
				"insert into `order_item` (`order_id`,`product_id`,`name`,`price`,`currency`,`quantity`) values (?,?,?,?,?,?)",
				orderId, it.ProductId, it.Name, it.Price, it.Currency, it.Quantity); err != nil {
				return err
			}
		}
		return nil
	})
}
