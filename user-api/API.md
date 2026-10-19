# user-api 接口文档

Base URL：`http://localhost:8888`

所有受保护接口需在请求头携带 `Authorization: Bearer <token>`（由登录接口获取）。

## 端点

### 注册（公开）

`POST /api/users/register`

请求体：

```json
{ "email": "string(邮箱)", "password": "string(≥6位)", "name": "string" }
```

响应 200：

```json
{ "id": 1, "email": "alice@example.com", "name": "Alice" }
```

### 登录（公开）

`POST /api/users/login`

请求体：

```json
{ "email": "string", "password": "string" }
```

响应 200：

```json
{ "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." }
```

### 创建用户（JWT）

`POST /api/users`

请求体：

```json
{ "email": "string", "name": "string" }
```

### 获取用户（JWT）

`GET /api/users/:id`

### 更新用户（JWT）

`PUT /api/users/:id`

请求体：

```json
{ "name": "string" }
```

### 删除用户（JWT）

`DELETE /api/users/:id`

### 用户列表（JWT）

`GET /api/users?page=1`

响应 200：

```json
{ "total": 100, "users": [ { "id": 1, "email": "...", "name": "..." } ] }
```

## 错误码

| 状态码 | 含义 |
|--------|------|
| 400 | invalid input：参数校验失败 |
| 401 | unauthorized：未认证或凭证错误 |
| 403 | forbidden：无权访问 |
| 404 | not found：用户不存在 |
| 500 | internal error：服务器内部错误 |

错误响应体：

```json
{ "message": "invalid input" }
```

> 注：JWT 中间件在拒绝非法/过期 token 时，响应体由 go-zero 框架控制，未必使用上述 envelope。
