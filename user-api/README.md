# user-api

基于 go-zero 的用户管理服务（REST API）。提供用户注册、登录（签发 JWT），以及用户的增删改查。

按 go-zero 官方 AI 生态（ai-context）的 **New API Service** 流程生成：
先写 `user.api` 契约 → `goctl api validate` → `goctl api go` 生成骨架 → 实现业务逻辑 → 编译验证。

## 技术栈

- [go-zero](https://github.com/zeromicro/go-zero)（`rest`）
- MySQL（由 `goctl model mysql ddl` 从 `user.sql` 生成）
- JWT 认证（HS256，登录签发、受保护接口校验）
- 密码 `bcrypt` 哈希
- `go-playground/validator/v10` 参数校验

## 目录结构

- `user.api`：API 契约（single source of truth）
- `internal/handler`：HTTP 处理（goctl 生成）
- `internal/logic`：业务逻辑（含真实校验与 model 调用）
- `internal/svc`：依赖装配（`ServiceContext`：model + validator）
- `internal/config`：配置定义
- `internal/model`：MySQL model（goctl 生成 + 自定义 `Count` / `List` 分页）
- `internal/apperror`：统一错误映射（4xx 暴露文案、5xx 仅记录）
- `internal/auth`：JWT claims 提取

## 配置

编辑 `etc/user-api.yaml`，或使用环境变量（启动已启用 `conf.UseEnv()`）：

```yaml
Name: user-api
Host: 0.0.0.0
Port: 8888
MySQL:
  DataSource: "${MYSQL_DATASOURCE}"
Auth:
  AccessSecret: "${AUTH_ACCESSSECRET}"
  AccessExpire: 3600
```

> 环境变量名严格对应 yaml 字段（大小写）：`MySQL.DataSource` → `MYSQL_DATASOURCE`，
> `Auth.AccessSecret` → `AUTH_ACCESSSECRET`，`Auth.AccessExpire` → `AUTH_ACCESSEXPIRE`。
> 直接编辑 `etc/user-api.yaml` 填值也可，无需环境变量。

MySQL DSN 示例：

```
user:password@tcp(127.0.0.1:3306)/user_db?charset=utf8mb4&parseTime=true
```

建表语句见 `user.sql`。

## 运行

```bash
cd user-api
go run user.go -f etc/user-api.yaml

# 或先编译后运行
go build -o user-api.exe && ./user-api.exe -f etc/user-api.yaml
```

## 接口示例

注册：

```bash
curl -X POST http://localhost:8888/api/users/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"secret123","name":"Alice"}'
```

登录（返回 token）：

```bash
curl -X POST http://localhost:8888/api/users/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"secret123"}'
# => { "token": "eyJ..." }
```

携带 JWT 访问受保护接口：

```bash
curl http://localhost:8888/api/users/1 \
  -H "Authorization: Bearer $TOKEN"
```

## 测试

```bash
go test ./...
```

## 说明 / 待完善

- JWT 中间件把 claims 注入 `context` 的 key 依 go-zero 版本而定；`internal/auth/claims.go`
  当前按 `ctx.Value("userId")` 提取数字 userId，请按实际版本校准。
- 本服务为示例骨架，生产前建议补充：限流、审计、软删除、事务、更细的权限模型。
