package pay

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/product-api/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

// 支付完成回调逻辑：Webhook 由 Stripe / PayPal 主动推送，按 orderNo 标记订单已支付。
// 生产环境建议配置 Webhook 密钥做签名校验；未配置时以 dev 透传方式处理（仅本地测试用）。

type (
	PayLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
)

func NewPayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PayLogic {
	return &PayLogic{logx.WithContext(ctx), ctx, svcCtx}
}

// MarkPaidByOrderNo 把指定订单标记为已支付（幂等）。
func (l *PayLogic) MarkPaidByOrderNo(orderNo string) error {
	order, err := l.svcCtx.OrdersModel.FindOneByOrderNo(l.ctx, orderNo)
	if err != nil {
		return err
	}
	if order.Status == "paid" {
		return nil
	}
	order.Status = "paid"
	order.PaidAt = nullTime(time.Now())
	return l.svcCtx.OrdersModel.Update(l.ctx, order)
}

// ---- Stripe Webhook ----

type stripeEvent struct {
	Type string `json:"type"`
	Data struct {
		Object struct {
			Metadata struct {
				OrderNo string `json:"orderNo"`
			} `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}

func (l *PayLogic) HandleStripeWebhook(body []byte, sigHeader string) error {
	if l.svcCtx.StripeWebhookSecret != "" {
		if !verifyStripeSignature(body, sigHeader, l.svcCtx.StripeWebhookSecret) {
			return fmt.Errorf("stripe signature verification failed")
		}
	} else {
		logx.Infof("[pay:webhook] StripeWebhook secret not set; dev passthrough (do NOT use in production)")
	}

	var ev stripeEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	if ev.Type != "checkout.session.completed" {
		return nil // 忽略非支付完成事件
	}
	orderNo := ev.Data.Object.Metadata.OrderNo
	if orderNo == "" {
		return fmt.Errorf("stripe event missing orderNo metadata")
	}
	if err := l.MarkPaidByOrderNo(orderNo); err != nil {
		return err
	}
	logx.Infof("[pay:webhook] Stripe order %s marked paid", orderNo)
	return nil
}

func verifyStripeSignature(payload []byte, sigHeader, secret string) bool {
	// 格式：t=timestamp, v1=signature, v0=...
	parts := strings.Split(sigHeader, ",")
	var ts, sig string
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) != 2 {
			continue
		}
		if kv[0] == "t" {
			ts = kv[1]
		} else if kv[0] == "v1" {
			sig = kv[1]
		}
	}
	if ts == "" || sig == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(sig))
}

// ---- PayPal Webhook ----

type paypalEvent struct {
	EventType string `json:"event_type"`
	Resource  struct {
		CustomID       string `json:"custom_id"`
		SupplementalID string `json:"supplementary_data"`
	} `json:"resource"`
}

func (l *PayLogic) HandlePaypalWebhook(body []byte, headers map[string]string) error {
	if l.svcCtx.PayPalWebhookID != "" {
		if !verifyPaypalWebhook(l.svcCtx, body, headers) {
			return fmt.Errorf("paypal webhook verification failed")
		}
	} else {
		logx.Infof("[pay:webhook] PayPalWebhookID not set; dev passthrough (do NOT use in production)")
	}

	var ev paypalEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	switch ev.EventType {
	case "CHECKOUT.ORDER.APPROVED", "PAYMENT.CAPTURE.COMPLETED":
		orderNo := ev.Resource.CustomID
		if orderNo == "" {
			return fmt.Errorf("paypal event missing custom_id")
		}
		if err := l.MarkPaidByOrderNo(orderNo); err != nil {
			return err
		}
		logx.Infof("[pay:webhook] PayPal order %s marked paid", orderNo)
	}
	return nil
}

func verifyPaypalWebhook(svcCtx *svc.ServiceContext, body []byte, headers map[string]string) bool {
	clientID := svcCtx.Config.Payment.PayPalClientID
	secret := svcCtx.Config.Payment.PayPalSecret
	mode := svcCtx.Config.Payment.PayPalMode
	base := "https://api.sandbox.paypal.com"
	if mode == "live" {
		base = "https://api.paypal.com"
	}
	// 取 access token
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/oauth2/token", strings.NewReader(form.Encode()))
	req.SetBasicAuth(clientID, secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		logx.Errorf("[pay:webhook] paypal token fetch failed: %v", err)
		return false
	}
	defer resp.Body.Close()
	tb, _ := io.ReadAll(resp.Body)
	var tk struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(tb, &tk); err != nil || tk.AccessToken == "" {
		return false
	}
	// 调用官方校验接口
	payload := map[string]interface{}{
		"transmission_id":   headers["Paypal-Transmission-Id"],
		"transmission_time": headers["Paypal-Transmission-Time"],
		"transmission_sig":  headers["Paypal-Transmission-Sig"],
		"cert_url":          headers["Paypal-Cert-Url"],
		"auth_algo":         headers["Paypal-Auth-Algo"],
		"webhook_id":        svcCtx.PayPalWebhookID,
		"webhook_event":     json.RawMessage(body),
	}
	pb, _ := json.Marshal(payload)
	vreq, _ := http.NewRequest(http.MethodPost, base+"/v1/notifications/verify-webhook-signature", strings.NewReader(string(pb)))
	vreq.Header.Set("Authorization", "Bearer "+tk.AccessToken)
	vreq.Header.Set("Content-Type", "application/json")
	vresp, err := client.Do(vreq)
	if err != nil {
		return false
	}
	defer vresp.Body.Close()
	vb, _ := io.ReadAll(vresp.Body)
	var vr struct {
		VerificationStatus string `json:"verification_status"`
	}
	if err := json.Unmarshal(vb, &vr); err != nil {
		return false
	}
	return strings.EqualFold(vr.VerificationStatus, "SUCCESS")
}

// nullTime 构造 sql.NullTime（与 user/logic/helpers 保持一致）。
func nullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}
