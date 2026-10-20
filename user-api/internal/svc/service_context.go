// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"database/sql"
	"time"

	"example.com/user-api/internal/cache"
	"example.com/user-api/internal/config"
	"example.com/user-api/internal/model"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config    config.Config
	UserModel model.UserModel
	Validator *validator.Validate
	Cache     *cache.Cache
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 数据库连接池封顶（避免高并发打满 MySQL；与 product-api 一致）
	db, err := sql.Open("mysql", c.MySQL.DataSource)
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(120)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(time.Hour)
	conn := sqlx.NewSqlConnFromDB(db)

	// Redis 客户端（用于用户只读接口缓存旁路）；连接延迟建立，启动不依赖 Redis。
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Host,
		Password:     c.Redis.Pass,
		DialTimeout:  500 * time.Millisecond,
		ReadTimeout:  200 * time.Millisecond,
		WriteTimeout: 200 * time.Millisecond,
		MaxRetries:   0,
		PoolSize:     50,
	})

	return &ServiceContext{
		Config:    c,
		UserModel: model.NewUserModel(conn),
		Validator: validator.New(),
		Cache:     cache.New(rdb),
	}
}
