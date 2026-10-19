// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	"example.com/product-api/internal/notify"
)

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
	// 首页 Banner 图片地址（由前端静态资源提供，生产可改为 CDN 地址）
	Banner string `json:",default=/uploads/products/hero.png"`

	// 支付配置：Provider=mock 时走本地模拟支付（无需密钥即可演示）；
	// 设为 stripe 并填 StripeKey → 真实 Stripe Checkout；
	// 设为 paypal 并填 PayPalClientID/PayPalSecret → 真实 PayPal（sandbox/live 由 PayPalMode 决定）。
	// 待用户填真实密钥（见 API.md 标注「待审核」）。
	Payment struct {
		Provider        string `json:",default=mock"`
		StripeKey       string `json:",default="`
		StripeWebhook   string `json:",default="`
		PayPalClientID  string `json:",default="`
		PayPalSecret    string `json:",default="`
		PayPalMode      string `json:",default=sandbox"`
		PayPalWebhookID string `json:",default="`
		SuccessURL      string `json:",default=http://localhost:5173/checkout/success"`
		CancelURL       string `json:",default=http://localhost:5173/cart"`
	}

	// 邮件通知：Enabled=false 时仅写日志（本地可跑）；填 SMTP 后真实发送
	Mail notify.MailConfig

	// 文件上传（后台商品多图）：落盘目录与对外访问基址
	Upload struct {
		Dir     string `json:",default=./web/public/uploads/products"`
		BaseURL string `json:",default=/uploads/products"`
	}

	// 缓存（公共只读接口缓存旁路）：Redis 地址；未启动 Redis 时自动降级到 DB
	Redis struct {
		Host string `json:",default=127.0.0.1:6379"`
		Pass string `json:",default="`
	}
}
