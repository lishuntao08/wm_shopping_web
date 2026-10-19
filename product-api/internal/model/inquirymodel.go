package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ InquiryModel = (*customInquiryModel)(nil)

type (
	// InquiryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInquiryModel.
	InquiryModel interface {
		inquiryModel
		withSession(session sqlx.Session) InquiryModel
		FindByUser(ctx context.Context, userId int64) ([]*Inquiry, error)
		CreateWithItems(ctx context.Context, data *Inquiry, items []*InquiryItem) error
	}

	customInquiryModel struct {
		*defaultInquiryModel
	}
)

// NewInquiryModel returns a model for the database table.
func NewInquiryModel(conn sqlx.SqlConn) InquiryModel {
	return &customInquiryModel{
		defaultInquiryModel: newInquiryModel(conn),
	}
}

func (m *customInquiryModel) withSession(session sqlx.Session) InquiryModel {
	return NewInquiryModel(sqlx.NewSqlConnFromSession(session))
}

// FindByUser returns a user's inquiries, newest first.
func (m *customInquiryModel) FindByUser(ctx context.Context, userId int64) ([]*Inquiry, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `id` desc", inquiryRows, m.table)
	var list []*Inquiry
	if err := m.conn.QueryRowsCtx(ctx, &list, query, userId); err != nil {
		return nil, err
	}
	return list, nil
}

// CreateWithItems persists the inquiry and its items atomically.
func (m *customInquiryModel) CreateWithItems(ctx context.Context, data *Inquiry, items []*InquiryItem) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("insert into %s (`user_id`,`status`,`contact_email`,`note`) values (?,?,?,?)", m.table),
			data.UserId, data.Status, data.ContactEmail, data.Note)
		if err != nil {
			return err
		}
		inqId, err := res.LastInsertId()
		if err != nil {
			return err
		}
		data.Id = inqId
		for _, it := range items {
			if _, err := session.ExecCtx(ctx,
				"insert into `inquiry_item` (`inquiry_id`,`product_id`,`name`,`price`,`currency`,`quantity`) values (?,?,?,?,?,?)",
				inqId, it.ProductId, it.Name, it.Price, it.Currency, it.Quantity); err != nil {
				return err
			}
		}
		return nil
	})
}
