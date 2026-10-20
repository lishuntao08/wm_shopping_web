# LUMORA — 跨境电商商品展示站点

一套可商用的外贸（B2C 跨境零售）商品网站示例，技术栈沿用本项目已有的 **go-zero 后端 + Vue3 前端** 全栈。参考亚马逊 / 淘宝的货架式浏览体验，已具备商品展示 + 购物与支付骨架（购物车 / 下单 / 支付网关抽象，默认 `mock` 本地可跑），并在商品详情页实现淘宝式富详情（视频 / 参数 / 规格联动加价 / 多图 / 详情文本），全部字段均可由管理后台编辑。

> 站点品牌：LUMORA ｜ 文案：英文为主，中文可切换（i18n） ｜ 商品图为项目自带演示图（可选通过 `scripts/gen_images.py` + SenseNova 重新生成）。

---

## 技术架构

```
┌──────────┐      ┌──────────────────────┐
│ web(Vue3)│─/api►│ 反向代理 / 分流         │
│ i18n/账户 │      │ Vite(dev)/Nginx(prod) │
└──────────┘      └───┬──────────────┬────┘
                      │              │
                ┌─────▼─────┐  ┌─────▼──────┐
                │ user-api  │  │ product-api│
                │  :8888    │  │  :8889     │
                └─────┬─────┘  └─────┬──────┘
        Cache-aside   │              │   Cache-aside
             ┌────────▼──────────────▼────────┐
             │  Redis 7+  (:6379)               │  旁路缓存：读命中免打 DB
             └─────────────────────────────────┘
             ┌────────▼──────────────▼────────┐
             │  MySQL 9.x  (user_db/shop_db)  │  连接池封顶 + max_connections=500
             └─────────────────────────────────┘
```

- **跨服务鉴权**：`user-api` 签发 JWT（带 `email`/`role` claims），`product-api` 用 **同一 `AccessSecret`** 在本地校验并做 admin 网关，**两个服务彼此不互相调用**（无 RPC、无互调 HTTP），仅共享密钥与各自独立的数据库 / 缓存。
- **缓存（Redis 旁路）**：两个服务均接入 Redis 做读缓存，公共只读接口命中缓存可大幅减少 DB 压力；Redis 未启动或不可用时自动降级为直接查 DB，服务无感。详见「缓存与性能优化」一节。
- **图片**：商品 / 分类图落在前端 `web/public/uploads/products/`（当前为项目自带演示图），构建后随 `dist/` 静态发布；如需替换，可用可选脚本 `scripts/gen_images.py`（SenseNova）重新生成。API 仅存储相对路径。

> 前端是真正把两个后端「串起来」的角色：先调 `user-api` 登录拿 JWT，再带 JWT 调 `product-api`。

---

## 目录结构

```
go_pro/
├─ user-api/            # 已有的用户服务（登录/注册/JWT，已扩展 admin 标记）
├─ product-api/         # 本次新建：商品/分类服务 + 管理端（API.md/README.md）
├─ web/                 # Vue3 + Vite + Pinia + vue-i18n 前端
│  ├─ src/
│  │  ├─ i18n/          # 英文/中文文案
│  │  ├─ api/           # catalog(公开) / admin(写) / user
│  │  ├─ stores/        # auth / locale / inquiry(pinia)
│  │  ├─ components/    # Header/Footer/ProductCard/CategoryCard/Pagination
│  │  ├─ layouts/       # StorefrontLayout / AdminLayout
│  │  ├─ views/         # 首页/分类/详情/搜索/账户 + admin/管理页
│  │  └─ types/         # 前端类型
│  └─ public/uploads/products/   # 商品图
├─ scripts/
│  ├─ gen_images.py     # SenseNova 出图 + 落盘 + manifest
│  ├─ test_api.py       # 后端 E2E 测试
│  └─ loadtest/         # 压测工具（零依赖，详见其内 README.md）
│     ├─ loadtest.py    # 单 URL / 场景 / 多进程(-P) 压测
│     ├─ README.md      # 使用文档
│     ├─ DESIGN.md      # 技术设计文档
│     └─ scenarios.example.json  # 预置 product-api 公共端点场景
├─ start-dev.bat        # 一键启动开发环境（Windows）
└─ README.md
```

---

## 环境要求

- Go 1.21+（本机 1.26.5）
- Node 18+（本机 22.22.2）
- MySQL 8/9（本机 9.7.1，root/123456）
- Redis 7+（可选，本机 127.0.0.1:6379 无密码；未启动则自动降级到 DB）
- Python 3.10+（出图 / 测试 / 压测脚本用）

---

## 快速开始（开发模式）

1. 启动 MySQL，并建库灌种（只需一次）：
   ```bash
   mysql -uroot -p < product-api/product.sql
   mysql -uroot -p < product-api/seed.sql
   ```
2. （可选）启动 Redis，用于开启缓存加速：
   ```bash
   redis-server   # 默认 127.0.0.1:6379 即可，无需改配置
   ```
3. 双击 `start-dev.bat`（或手动）：
   ```bash
   cd user-api   && go run .      # :8888
   cd product-api && go run .      # :8889
   cd web        && npm install && npm run dev   # :5173
   ```
4. 浏览器打开 http://localhost:5173

**默认管理员账号**：`admin@example.com` / `Admin123`
（在 `user-api/etc/user-api.yaml` 与 `product-api/etc/product-api.yaml` 的 `Auth.AdminEmails` 中保持一致；JWT 中的 `role=admin` 由该白名单推导。）

进入后台：登录后点右上角 **Admin**，或访问 `/admin`（分类管理 / 商品管理）。

---

## 主要功能

**商城（公开）**
- 首页：Hero Banner + 分类导航 + 精选推荐 + 新品上架
- 分类页：按分类筛选、排序（最新 / 价格升降）、分页
- 商品详情：主图悬停放大镜 + 视频播放、图集缩略图、价格、库存、描述、商品参数表、规格选择（联动改价）、详情多图与详情文本（纯文本多段）
- 搜索：关键词全文检索，结果分页
- 询价单（wishlist）：纯前端 localStorage，可一键邮件发送给销售
- 多语言：右上角 EN / 中文 切换，UI 文案即时切换
- 账户中心：登录态、邮箱展示、管理员入口

**管理后台（需 admin）**
- 分类管理：增删改查
- 商品管理：增删改查（分类、价格、库存、精选、主图 / 图集）；并可编辑视频链接、商品参数（键值对）、规格（规格组 + 选项联动加价）、详情图集、详情文本
- 列表复用公开接口，写接口走 `/api/admin/*` 并由 JWT 守卫

**购物与支付（骨架，默认本地可跑）**
- 购物车：增删改查（JWT 用户维度，落 `shop_db`）
- 下单：购物车结算生成订单 + 订单明细，并清空购物车
- 支付网关：mock（默认，跳成功页免密钥）/ Stripe / PayPal 三选一；真实网关走官方 REST + Webhook 验签标记订单已付
- 订单确认邮件：默认写日志桩，配 SMTP 后真实发送
- 说明：支付默认不收真实款项；整套仍在 `product-api` 内，未拆为独立 RPC 服务

---

## 构建与上线（生产）

前端产物为纯静态文件，后端为两个 Go 二进制 + MySQL +（可选）Redis。推荐用 Nginx 反代：

```bash
cd web && npm run build     # 产出 web/dist/（含 uploads 静态资源）
```

Nginx 示例（将 `/api` 按前缀分流到两个 Go 服务，`/` 指向 dist）：

```nginx
server {
    listen 80;
    server_name shop.example.com;
    root /path/to/web/dist;
    index index.html;

    # SPA history 回退
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 商品目录 / 管理端 → product-api
    location ~ ^/api/(home|categories|products|admin) {
        proxy_pass http://127.0.0.1:8889;
        proxy_set_header Host $host;
    }
    # 用户相关 → user-api
    location /api/ {
        proxy_pass http://127.0.0.1:8888;
        proxy_set_header Host $host;
    }
}
```

数据库密码、JWT `AccessSecret`、Redis 密码等务必在生产环境改为强随机值，并通过环境变量注入（`user-api` 已支持 `conf.UseEnv()`）。

---

## 商品图（可选重新生成）

当前站点使用的是项目自带的演示图（位于 `web/public/uploads/products/`），无需任何生成步骤即可运行。

如需替换成自定义图，可用可选脚本通过 SenseNova 生成（需自备 token）：

```bash
python scripts/gen_images.py    # 读取 SenseNova token，生成 hero+6 品类+8 商品图
```
图会下载到 `web/public/uploads/products/`，并写 `manifest.json`。换图后重新 `npm run build` 即可。

---

## 缓存与性能优化

### Redis 旁路缓存（Cache-aside）
两个后端服务（`user-api` / `product-api`）均已接入 Redis，对**读多写少**的公共接口做旁路缓存：

- **读路径**：先查 Redis → 未命中再查 MySQL → 命中后写回并设 TTL（公共列表/详情 60s，用户列表 5min）。
- **写路径**：增删改成功后立即失效（Del）相关缓存 key，保证下一次读回源拿到新数据。
- **降级**：服务启动时对 Redis 做一次 `Ping` 探活，不可用时标记 `disabled`，此后所有缓存操作零成本短路回 DB，**不影响任何业务接口**（未启动 Redis 时请求照常 200）。
- **配置**：默认 `127.0.0.1:6379` 无密码，无需任何改动即可生效；若用非默认端口或有密码，需在 `user-api/etc/user-api.yaml` 与 `product-api/etc/product-api.yaml` 的 `Redis.Host` / `Redis.Pass` 同步修改。

> 关键收益：高并发下把「DB 连接池争用」从关键路径卸掉。实测 200 并发时吞吐从纯 DB 的 ~2486 RPS 提升到 ~4700 RPS（+89%），且随并发升高不再下滑。

### 数据库调优
- **连接池封顶**：两个服务均改用 `sql.Open` + `SetMaxOpenConns(120)` / `SetMaxIdleConns(20)` / `SetConnMaxLifetime(1h)`，避免突发连接把 MySQL 打满。
- **MySQL `max_connections`**：本机已调到 `500`（`my.ini` 持久化 + `SET GLOBAL` 即时生效）。

### 压测工具 `scripts/loadtest/`
纯 Python 标准库实现（**零依赖、无需 pip 安装**），用于本地验证吞吐与延迟：

```bash
# 单 URL 压测：100 并发、持续 30 秒
python scripts/loadtest/loadtest.py -u "http://127.0.0.1:8889/api/products" -c 100 -d 30

# 场景模式：按 JSON 文件批量压测多个端点
python scripts/loadtest/loadtest.py --scenario scripts/loadtest/scenarios.example.json -c 100 -d 30

# 多进程突破 Python 单进程瓶颈：4 个进程各 100 并发 = 有效并发 400
python scripts/loadtest/loadtest.py -u "..." -c 100 -d 30 -P 4
```

- 指标：`RPS`（吞吐）、`p50/p95/p99`（延迟分位）、`error%`（错误率），可加 `--json` 落盘报告。
- 设计要点：keep-alive 长连接（避免 localhost 临时端口耗尽假错误）、父进程聚合多进程结果。
- 完整用法与指标解读见 `scripts/loadtest/README.md`，架构与受控实验见 `scripts/loadtest/DESIGN.md`。

> 说明：同机压测时客户端与服务端抢 CPU，单进程数字是「测量天花板」而非系统真实上限；要逼出真实容量建议用独立压测机或 wrk/hey。

---

## 当前范围与后续可扩展

- ✅ 已做：商品展示全链路（后端 + 前端 + 图 + 文档 + 启动脚本）+ Redis 缓存旁路 + 压测工具 `scripts/loadtest/`
- ✅ 已做（购物与支付骨架）：购物车 / 下单（生成订单 + 清空购物车）/ 支付网关抽象（mock 默认免密钥、Stripe、PayPal 三选一，含 Webhook 验签与订单标记已付）/ 订单确认邮件（默认日志桩）
- ✅ 已做（商品富详情）：`product` 表新增 `video` / `params` / `specs` / `detail_images` / `detail_text` 五字段，前后端已打通；详情页支持放大镜、视频、规格联动改价、参数表、详情多图与详情文本；管理后台表单可对以上字段做结构化编辑（参数=键值行、规格=规格组+选项）
  - 说明：支付默认 `mock` 模式不收真实款项；填 Stripe / PayPal 密钥后走真实网关。该模块仍位于 `product-api` 进程内，尚未拆为独立 RPC 服务。
- ⏸️ 暂未做（已预留能力位）：真实货款结算 / 退款、物流、优惠券、支付服务拆分（独立 RPC）
- 🌐 登录 / 注册页当前为中文，可后续接入 i18n 双语
- 🔒 生产部署需替换密钥、加 HTTPS、加限流与 WAF
