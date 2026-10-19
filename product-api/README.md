# product-api

商城商品目录服务，基于 go-zero（REST + sqlx + JWT）。与前端的 `go_pro/web` 配套，组成跨境电商商品展示站点。

## 技术栈
- go-zero v1.10.3（rest）
- goctl 1.10.2 生成骨架
- MySQL（sqlx）
- JWT 鉴权（与 `user-api` 共用 `AccessSecret` 实现跨服务 admin 互认）

## 目录结构
- `product.api` 接口契约（`.api` 优先）
- `internal/types` 请求/响应类型（生成）
- `internal/handler` 路由与 handler（生成 + 手写）
- `internal/logic` 业务逻辑（手写）
- `internal/model` MySQL 模型（生成 + 扩展 `FindPage`/`FindAllSorted`）
- `internal/middleware/adminauthmiddleware.go` admin JWT 中间件
- `internal/converter` 实体 ↔ 类型转换（处理 `sql.NullString`、精选标记）
- `internal/apperror` 统一错误与响应（4xx 透传、5xx 不泄露）
- `etc/product-api.yaml` 配置（端口 8889、MySQL `shop_db`、JWT）

## 运行
```bash
# 依赖 MySQL 已建库（见 seed.sql），然后：
go build -o product-api.exe .
./product-api.exe -f etc/product-api.yaml
```
默认端口 8889。

## 建库与种子
```bash
mysql -uroot -p < product.sql   # 建 shop_db + 表
mysql -uroot -p < seed.sql      # 灌入 6 分类 + 8 商品 + 管理员库
```

## 配置要点
- `Auth.AccessSecret` 必须与 `user-api` 完全一致，否则 admin JWT 校验失败。
- `Auth.AdminEmails` 与 `user-api` 保持一致（默认包含 `admin@example.com`）。
- `Banner` 为首页 banner 图路径，指向静态资源（见前端 `web/public/uploads/products/`）。

## 商品图
商品/分类图片由 SenseNova 文生图生成（见 `../scripts/gen_images.py`），下载到前端 `web/public/uploads/products/`，构建后随 `dist/` 一起发布。API 中 `image`/`gallery` 存相对路径（如 `/uploads/products/prod_mug.png`），由前端/网关提供静态服务。
