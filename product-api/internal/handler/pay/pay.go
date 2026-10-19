package pay

import (
	"io"
	"net/http"

	"example.com/product-api/internal/logic/pay"
	"example.com/product-api/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// StripeWebhookHandler 接收 Stripe 支付完成回调（公开，由 Stripe 服务器调用）。
func StripeWebhookHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := pay.NewPayLogic(r.Context(), svcCtx)
		if err := l.HandleStripeWebhook(body, r.Header.Get("Stripe-Signature")); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"received":true}`))
	}
}

// PaypalWebhookHandler 接收 PayPal 支付完成回调（公开，由 PayPal 服务器调用）。
func PaypalWebhookHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		headers := map[string]string{
			"Paypal-Transmission-Id":   r.Header.Get("Paypal-Transmission-Id"),
			"Paypal-Transmission-Time": r.Header.Get("Paypal-Transmission-Time"),
			"Paypal-Transmission-Sig":  r.Header.Get("Paypal-Transmission-Sig"),
			"Paypal-Cert-Url":          r.Header.Get("Paypal-Cert-Url"),
			"Paypal-Auth-Algo":         r.Header.Get("Paypal-Auth-Algo"),
		}
		l := pay.NewPayLogic(r.Context(), svcCtx)
		if err := l.HandlePaypalWebhook(body, headers); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"received":true}`))
	}
}
