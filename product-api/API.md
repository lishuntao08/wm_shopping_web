# product-api 接口文档

商品目录服务（go-zero）。提供公开的商品/分类浏览接口，以及需要管理员 JWT 的写接口。

基础路径：`/api`
鉴权：公开接口无需登录；`/api/admin/*` 需要 `user-api` 签发的 JWT，且 `role=admin` 或邮箱在 `AccessSecret` 对应的 `AdminEmails` 白名单内（与 `user-api` 共用同一 `AccessSecret`）。

请求头：`Authorization: Bearer <token>`（仅 admin 接口需要）
响应：成功直接返回数据体（无 code 包装）；失败返回 `{"message":"..."}` 并带相应 HTTP 状态码（400/401/403/404/500）。

---

## 公开接口

### 首页聚合 `GET /api/home`
返回 banner + 分类 + 精选 + 新品。
```json
{
  "banner": "/uploads/products/hero.png",
  "categories": [{ "id": 1, "name": "Home & Kitchen", "slug": "home", "image": "/uploads/products/cat_home.png", "sort": 1 }],
  "featured": [ { "id": 1, "name": "...", "price": 19.9, "currency": "USD", "image": "...", "gallery": ["..."], "featured": true } ],
  "newArrivals": [ ... ]
}
```

### 分类列表 `GET /api/categories`
```json
{ "categories": [ { "id": 1, "name": "Home & Kitchen", "slug": "home", "image": "...", "sort": 1 } ] }
```

### 商品列表 `GET /api/products`
查询参数（均可选）：
- `categoryId` 分类 ID
- `keyword` 关键词（商品名模糊匹配）
- `sort`：`new`（默认，最新）/ `price_asc` / `price_desc`
- `featured` `true` 仅精选
- `page` 页码（默认 1，每页 12）

```json
{ "total": 8, "page": 1, "products": [ { "id": 1, "name": "...", "categoryId": 1, "price": 19.9, "currency": "USD", "image": "...", "gallery": ["..."], "stock": 200, "featured": true, "createdAt": "2026-..." } ] }
```

### 商品详情 `GET /api/products/:id`
返回单个商品完整信息（含 `gallery`、`description`、`stock`）。

---

## 管理端接口（需 admin JWT）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/admin/categories` | 新建分类 |
| PUT | `/api/admin/categories/:id` | 更新分类 |
| DELETE | `/api/admin/categories/:id` | 删除分类 |
| POST | `/api/admin/products` | 新建商品 |
| PUT | `/api/admin/products/:id` | 更新商品 |
| DELETE | `/api/admin/products/:id` | 删除商品 |
| POST | `/api/admin/upload` | 商品图片上传（multipart） |

### 新建分类 `POST /api/admin/categories`
```json
{ "name": "Home & Kitchen", "slug": "home", "image": "/uploads/products/cat_home.png", "sort": 1 }
```

### 新建商品 `POST /api/admin/products`
```json
{
  "categoryId": 1,
  "name": "Ceramic Coffee Mug Set",
  "slug": "ceramic-coffee-mug-set",
  "description": "A set of two matte pastel ceramic mugs.",
  "price": 19.90,
  "currency": "USD",
  "image": "/uploads/products/prod_mug.png",
  "gallery": ["/uploads/products/prod_mug.png"],
  "stock": 200,
  "featured": true
}
```
更新接口字段均可选（仅传需要改的字段）。

### 商品图片上传 `POST /api/admin/upload`
后台上传商品主图/图集图片，落盘到 `etc/product-api.yaml` 的 `Upload.Dir`，返回可公开访问的 URL（前端管理台据此填充 `image` / `gallery`）。

- 请求：`multipart/form-data`，字段名 `file`，单文件，最大 10MB。
- 允许类型：`.jpg .jpeg .png .webp .gif`（其它类型返回 `400 unsupported image type`）。
- 响应：`{ "url": "/uploads/products/1792322240605588400_4a60151b3451b295.png" }`
- 文件命名：`<纳秒时间戳>_<随机hex><原扩展名>`，避免覆盖；目录不存在时自动创建。
- 访问：`BaseURL`（默认 `/uploads/products`）由静态资源/前端 `public/` 提供；生产环境建议改为 CDN 或对象存储地址。

---

## 用户态接口（需登录 JWT）

`/api/cart`、`/api/orders`、`/api/inquiries`（查看）需要 `user-api` 签发的用户 JWT（任意登录用户）。

### 购物车
- `GET /api/cart` 列表（带商品快照与合计）
- `POST /api/cart` 加入：`{ "productId": 1, "quantity": 2 }`
- `PUT /api/cart/:id` 改数量：`{ "quantity": 3 }`
- `DELETE /api/cart/:id` 删除单项
- `DELETE /api/cart` 清空

### 订单
- `GET /api/orders` 我的订单列表
- `GET /api/orders/:id` 订单详情（含 items）
- `GET /api/orders/by-no/:orderNo` 按订单号查（需登录且订单归属本人，否则 403）
- `POST /api/orders` 下单：请求 `{ "contactName", "contactEmail", "shippingAddress?" }`，返回
  ```json
  {
    "id": 5, "orderNo": "LUM...", "status": "pending",
    "totalAmount": 22.6, "currency": "USD",
    "paymentProvider": "mock", "paymentUrl": "http://...?mock=1"
  }
  ```
  - 下单会清空购物车，并触发订单确认邮件（见 SMTP）。
  - `paymentProvider` 取自配置 `Payment.Provider`；`paymentUrl`：
    - `mock` → 本地成功页（`?mock=1`），前端随后调用下面的「支付确认」。
    - `stripe` → Stripe Checkout 会话地址，前端跳转后在 `success_url` 回跳。
    - `paypal` → PayPal 批准链接，前端跳转后在 `return_url` 回跳。
- `POST /api/orders/:id/pay` **仅 mock 用**：直接标记订单已支付（演示）。真实支付由 Webhook 完成。

### 询盘 / 联系（公开，无需登录）
- `POST /api/inquiries` 提交询盘（留资）：`{ "contactEmail", "note?", "items": [{ "productId", "name", "price", "currency", "quantity" }] }`，触发询盘通知邮件。
- `GET /api/inquiries`、`GET /api/inquiries/:id` 查看自己的询盘（需登录）。
- `POST /api/contact` 联系表单：`{ "name", "email", "subject", "message" }`，触发联系通知邮件。

---

## 支付网关与 Webhook

### 支付 Provider（配置 `Payment.Provider`）
| Provider | 说明 | 所需配置（待用户填真实值，标注「待审核」） |
| --- | --- | --- |
| `mock`（默认） | 本地演示，无需密钥，下单后跳成功页 | 无 |
| `stripe` | 真实 Stripe Checkout | `StripeKey`（sk_live_/sk_test_），`StripeWebhook`（Webhook 签名密钥） |
| `paypal` | 真实 PayPal 订单（OAuth2 + REST） | `PayPalClientID`、`PayPalSecret`、`PayPalMode`(sandbox/live)、`PayPalWebhookID` |

> 未配置对应密钥时自动回退 `mock` 并告警，保证本地可跑。

### 支付完成回调 Webhook（真实支付必接）
由 Stripe / PayPal 服务器主动推送，**公开、无需登录**：
- `POST /api/pay/webhook/stripe` — 校验 `Stripe-Signature`（配置了 `StripeWebhook` 时）；事件 `checkout.session.completed` 按 `metadata.orderNo` 标记订单 `paid`。
- `POST /api/pay/webhook/paypal` — 校验签名（配置了 `PayPalWebhookID` 时调用 PayPal 校验接口）；事件 `CHECKOUT.ORDER.APPROVED` / `PAYMENT.CAPTURE.COMPLETED` 按 `resource.custom_id` 标记订单 `paid`。
- **生产务必配置签名密钥**：未配置时以 dev 透传方式直接处理事件（仅本地测试，日志会告警）。
- 前端成功页（`/checkout/success`）会在回跳后按 `orderNo` 轮询 `GET /api/orders/by-no/:orderNo` 反映支付状态。

---

## 邮件通知（SMTP）
配置 `Mail`：
- `Enabled: true` 且 `Host`/`To` 非空时走真实 SMTP；否则仅写日志（本地可跑）。
- 支持 STARTTLS（非 465 端口）与 465 显式 TLS（`DialTLS: true`）。
- 触发时机：下单（订单确认）、联系表单、询盘提交，分别发往 `Mail.To`。

---

## 错误码
- `400` 参数校验失败（如价格为 0、必填为空），返回 `message` 说明。
- `401` 未携带/无效 JWT。
- `403` 非管理员。
- `404` 资源不存在。
- `500` 服务端内部错误（不泄露细节）。

## 默认管理员
`admin@example.com`（密码 `Admin123`，见 `etc/product-api.yaml` 的 `Auth.AdminEmails` 与 `user-api` 保持一致）。
