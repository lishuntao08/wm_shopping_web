package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ContactMessageModel = (*customContactMessageModel)(nil)

type (
	// ContactMessageModel is an interface to be customized, add more methods here,
	// and implement the added methods in customContactMessageModel.
	ContactMessageModel interface {
		contactMessageModel
		withSession(session sqlx.Session) ContactMessageModel
	}

	customContactMessageModel struct {
		*defaultContactMessageModel
	}
)

// NewContactMessageModel returns a model for the database table.
func NewContactMessageModel(conn sqlx.SqlConn) ContactMessageModel {
	return &customContactMessageModel{
		defaultContactMessageModel: newContactMessageModel(conn),
	}
}

func (m *customContactMessageModel) withSession(session sqlx.Session) ContactMessageModel {
	return NewContactMessageModel(sqlx.NewSqlConnFromSession(session))
}
