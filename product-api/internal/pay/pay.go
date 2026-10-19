package pay

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Gateway 抽象支付方式。mock 用于本地演示（无需密钥）；stripe / paypal 走真实网关。
type Gateway interface {
	// CreateCheckout 返回支付跳转地址；mock 时返回本地成功页地址。
	CreateCheckout(req CheckoutRequest) (string, error)
}

type CheckoutRequest struct {
	OrderNo    string
	Currency   string // 如 USD
	Email      string
	SuccessURL string
	CancelURL  string
	Items      []CheckoutItem
}

type CheckoutItem struct {
	Name      string
	UnitCents int64 // 以分为单位
	Quantity  int64
}

// ---- Mock 网关：本地可跑，直接跳成功页 ----

type mockGateway struct {
	successURL string
}

func (m *mockGateway) CreateCheckout(req CheckoutRequest) (string, error) {
	u := req.SuccessURL
	if strings.Contains(u, "?") {
		u += "&mock=1"
	} else {
		u += "?mock=1"
	}
	return u, nil
}

// ---- Stripe 网关：官方 REST API（无需 SDK） ----

type stripeGateway struct {
	secretKey  string
	successURL string
	cancelURL  string
	apiBase    string
}

type stripeSession struct {
	URL string `json:"url"`
}

func (s *stripeGateway) CreateCheckout(req CheckoutRequest) (string, error) {
	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("success_url", req.SuccessURL+"?session_id={CHECKOUT_SESSION_ID}&orderNo="+req.OrderNo)
	form.Set("cancel_url", req.CancelURL)
	form.Set("metadata[orderNo]", req.OrderNo)
	if req.Email != "" {
		form.Set("customer_email", req.Email)
	}
	cur := strings.ToLower(req.Currency)
	if cur == "" {
		cur = "usd"
	}
	for i, it := range req.Items {
		prefix := fmt.Sprintf("line_items[%d]", i)
		form.Set(prefix+"[quantity]", strconv.FormatInt(it.Quantity, 10))
		form.Set(prefix+"[price_data][currency]", cur)
		form.Set(prefix+"[price_data][product_data][name]", it.Name)
		form.Set(prefix+"[price_data][unit_amount]", strconv.FormatInt(it.UnitCents, 10))
	}

	apiURL := s.apiBase + "/v1/checkout/sessions"
	httpReq, err := http.NewRequest(http.MethodPost, apiURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+s.secretKey)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stripe error %d: %s", resp.StatusCode, string(body))
	}
	var session stripeSession
	if err := json.Unmarshal(body, &session); err != nil {
		return "", err
	}
	if session.URL == "" {
		return "", fmt.Errorf("stripe returned empty url")
	}
	return session.URL, nil
}

// ---- PayPal 网关：OAuth2 + REST 订单 API（无需 SDK） ----

type paypalGateway struct {
	clientID   string
	secret     string
	mode       string // sandbox | live
	successURL string
	cancelURL  string
}

func (p *paypalGateway) baseURL() string {
	if p.mode == "live" {
		return "https://api.paypal.com"
	}
	return "https://api.sandbox.paypal.com"
}

type paypalToken struct {
	AccessToken string `json:"access_token"`
}

func (p *paypalGateway) getAccessToken() (string, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	apiURL := p.baseURL() + "/v1/oauth2/token"
	httpReq, err := http.NewRequest(http.MethodPost, apiURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	httpReq.SetBasicAuth(p.clientID, p.secret)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("paypal token error %d: %s", resp.StatusCode, string(body))
	}
	var tk paypalToken
	if err := json.Unmarshal(body, &tk); err != nil {
		return "", err
	}
	if tk.AccessToken == "" {
		return "", fmt.Errorf("paypal returned empty access token")
	}
	return tk.AccessToken, nil
}

type paypalOrderResp struct {
	ID    string `json:"id"`
	Links []struct {
		Rel  string `json:"rel"`
		Href string `json:"href"`
	} `json:"links"`
}

func (p *paypalGateway) CreateCheckout(req CheckoutRequest) (string, error) {
	token, err := p.getAccessToken()
	if err != nil {
		return "", err
	}

	cur := strings.ToUpper(req.Currency)
	if cur == "" {
		cur = "USD"
	}
	// PayPal 金额单位为「元」（非分），汇总并四舍五入两位小数
	var totalCents int64
	for _, it := range req.Items {
		totalCents += it.UnitCents * it.Quantity
	}
	amount := fmt.Sprintf("%.2f", float64(totalCents)/100.0)

	order := map[string]interface{}{
		"intent": "CAPTURE",
		"purchase_units": []map[string]interface{}{
			{
				"custom_id": req.OrderNo, // 回调/Webhook 中据此关联订单
				"amount": map[string]interface{}{
					"currency_code": cur,
					"value":         amount,
				},
			},
		},
		"application_context": map[string]interface{}{
			"return_url": req.SuccessURL + "?orderNo=" + req.OrderNo + "&provider=paypal",
			"cancel_url": req.CancelURL,
		},
	}

	bodyBytes, _ := json.Marshal(order)
	apiURL := p.baseURL() + "/v2/checkout/orders"
	httpReq, err := http.NewRequest(http.MethodPost, apiURL, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Prefer", "return=representation")

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}, Timeout: 15 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("paypal order error %d: %s", resp.StatusCode, string(body))
	}
	var pr paypalOrderResp
	if err := json.Unmarshal(body, &pr); err != nil {
		return "", err
	}
	for _, lk := range pr.Links {
		if lk.Rel == "approve" {
			return lk.Href, nil
		}
	}
	return "", fmt.Errorf("paypal returned no approve link")
}

// New 根据 provider 选择网关。
// provider=mock（或留空）→ 本地模拟；provider=stripe 且 StripeKey 非空 → Stripe；
// provider=paypal 且 ClientID/Secret 非空 → PayPal；否则回退 mock 并告警。
func New(provider, stripeKey, paypalClientID, paypalSecret, paypalMode, successURL, cancelURL string) Gateway {
	switch provider {
	case "stripe":
		if stripeKey != "" {
			return &stripeGateway{
				secretKey:  stripeKey,
				successURL: successURL,
				cancelURL:  cancelURL,
				apiBase:    "https://api.stripe.com",
			}
		}
		logx.Error("payment provider=stripe but no StripeKey configured; falling back to mock")
	case "paypal":
		if paypalClientID != "" && paypalSecret != "" {
			return &paypalGateway{
				clientID:   paypalClientID,
				secret:     paypalSecret,
				mode:       paypalMode,
				successURL: successURL,
				cancelURL:  cancelURL,
			}
		}
		logx.Error("payment provider=paypal but no ClientID/Secret configured; falling back to mock")
	}
	return &mockGateway{successURL: successURL}
}
