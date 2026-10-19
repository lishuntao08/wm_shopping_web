// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"example.com/product-api/internal/config"
	"example.com/product-api/internal/middleware"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/notify"
	"example.com/product-api/internal/pay"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config           config.Config
	AdminAuth        rest.Middleware
	UserAuth         rest.Middleware
	ProductModel     model.ProductModel
	CategoryModel    model.CategoryModel
	CartItemModel    model.CartItemModel
	OrdersModel      model.OrdersModel
	OrderItemModel   model.OrderItemModel
	InquiryModel     model.InquiryModel
	InquiryItemModel model.InquiryItemModel
	ContactModel     model.ContactMessageModel
	Notifier         *notify.Notifier
	PaymentGateway   pay.Gateway
	StripeWebhookSecret string
	PayPalWebhookID     string
	Validator        *validator.Validate
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)
	return &ServiceContext{
		Config:           c,
		AdminAuth:        middleware.NewAdminAuthMiddleware(c.Auth.AccessSecret, c.Auth.AdminEmails).Handle,
		UserAuth:         middleware.NewUserAuthMiddleware(c.Auth.AccessSecret).Handle,
		ProductModel:     model.NewProductModel(conn),
		CategoryModel:    model.NewCategoryModel(conn),
		CartItemModel:    model.NewCartItemModel(conn),
		OrdersModel:      model.NewOrdersModel(conn),
		OrderItemModel:   model.NewOrderItemModel(conn),
		InquiryModel:     model.NewInquiryModel(conn),
		InquiryItemModel: model.NewInquiryItemModel(conn),
		ContactModel:     model.NewContactMessageModel(conn),
		Notifier:            notify.NewNotifier(c.Mail),
		PaymentGateway:      pay.New(c.Payment.Provider, c.Payment.StripeKey, c.Payment.PayPalClientID, c.Payment.PayPalSecret, c.Payment.PayPalMode, c.Payment.SuccessURL, c.Payment.CancelURL),
		StripeWebhookSecret: c.Payment.StripeWebhook,
		PayPalWebhookID:     c.Payment.PayPalWebhookID,
		Validator:           validator.New(),
	}
}
