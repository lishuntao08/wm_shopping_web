// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"example.com/user-api/internal/config"
	"example.com/user-api/internal/model"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config    config.Config
	UserModel model.UserModel
	Validator *validator.Validate
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)
	return &ServiceContext{
		Config:    c,
		UserModel: model.NewUserModel(conn),
		Validator: validator.New(),
	}
}
