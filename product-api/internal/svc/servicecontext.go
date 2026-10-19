// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"database/sql"
	"time"

	"example.com/product-api/internal/cache"
	"example.com/product-api/internal/config"
	"example.com/product-api/internal/middleware"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/notify"
	"example.com/product-api/internal/pay"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config              config.Config
	AdminAuth           rest.Middleware
	UserAuth            rest.Middleware
	ProductModel        model.ProductModel
	CategoryModel       model.CategoryModel
	CartItemModel       model.CartItemModel
	OrdersModel         model.OrdersModel
	OrderItemModel      model.OrderItemModel
	InquiryModel        model.InquiryModel
	InquiryItemModel    model.InquiryItemModel
	ContactModel        model.ContactMessageModel
	Notifier            *notify.Notifier
	PaymentGateway      pay.Gateway
	StripeWebhookSecret string
	PayPalWebhookID     string
	Validator           *validator.Validate
	// Cache 公共只读接口缓存（Redis 未启动时为零值，自动降级到 DB）
	Cache *cache.Cache
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 数据库连接池封顶：避免高并发下连接数无限增长打满 MySQL。
	// 上限取 MySQL max_connections(500) 的安全水位；超过则排队等待而非报错。
	db, err := sql.Open("mysql", c.MySQL.DataSource)
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(120)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(time.Hour)
	conn := sqlx.NewSqlConnFromDB(db)

	// Redis 客户端（用于公共只读接口缓存旁路）；连接延迟建立，启动不依赖 Redis。
	// 设激进超时 + 不重试：Redis 不可用时每次操作都快速失败（配合 cache 的 disabled 短路），
	// 不会因反复重拨拖慢请求。
	rdb := redis.NewClient(&redis.Options{
		Addr:            c.Redis.Host,
		Password:        c.Redis.Pass,
		DialTimeout:     200 * time.Millisecond,
		ReadTimeout:     200 * time.Millisecond,
		WriteTimeout:    200 * time.Millisecond,
		PoolTimeout:     300 * time.Millisecond,
		MaxRetries:      0,
		MinRetryBackoff: 0,
		MaxRetryBackoff: 0,
	})

	return &ServiceContext{
		Config:              c,
		AdminAuth:           middleware.NewAdminAuthMiddleware(c.Auth.AccessSecret, c.Auth.AdminEmails).Handle,
		UserAuth:            middleware.NewUserAuthMiddleware(c.Auth.AccessSecret).Handle,
		ProductModel:        model.NewProductModel(conn),
		CategoryModel:       model.NewCategoryModel(conn),
		CartItemModel:       model.NewCartItemModel(conn),
		OrdersModel:         model.NewOrdersModel(conn),
		OrderItemModel:      model.NewOrderItemModel(conn),
		InquiryModel:        model.NewInquiryModel(conn),
		InquiryItemModel:    model.NewInquiryItemModel(conn),
		ContactModel:        model.NewContactMessageModel(conn),
		Cache:               cache.New(rdb),
		Notifier:            notify.NewNotifier(c.Mail),
		PaymentGateway:      pay.New(c.Payment.Provider, c.Payment.StripeKey, c.Payment.PayPalClientID, c.Payment.PayPalSecret, c.Payment.PayPalMode, c.Payment.SuccessURL, c.Payment.CancelURL),
		StripeWebhookSecret: c.Payment.StripeWebhook,
		PayPalWebhookID:     c.Payment.PayPalWebhookID,
		Validator:           validator.New(),
	}
}
