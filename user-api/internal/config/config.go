// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MySQL struct {
		DataSource string
	}
	Auth struct {
		AccessSecret string
		AccessExpire int64
		AdminEmails  []string
	}
	// 缓存（用户只读接口缓存旁路）：Redis 地址；未启动 Redis 时自动降级到 DB
	Redis struct {
		Host string `json:",default=127.0.0.1:6379"`
		Pass string `json:",default="`
	}
}
