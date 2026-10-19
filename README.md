# LUMORA — 跨境电商商品展示站点

一套可商用的外贸（B2C 跨境零售）商品网站示例，技术栈沿用本项目已有的 **go-zero 后端 + Vue3 前端** 全栈。参考亚马逊 / 淘宝的货架式浏览体验，当前阶段 **只做商品展示**（无购物车 / 下单 / 真实支付），并预留了购物车、下单、支付的能力位。

> 站点品牌：LUMORA ｜ 文案：英文为主，中文可切换（i18n） ｜ 商品图为 AI 生成（SenseNova）。

---

## 技术架构

```
┌─────────────────────────┐         ┌──────────────────────────┐
│  前端  web/ (Vue3+Vite)  │         │         反向代理          │
│  - 商城/账户/管理后台 UI  │  /api   │  Vite(dev) / Nginx(prod) │
│  - i18n(EN/ZH)           │ ─────► │  按路径分流               │
│  - 询价单(wishlist)      │         └──────┬───────────┬──────┘
└─────────────────────────┘                │           │
                                            ▼           ▼
                                 ┌────────────────┐  ┌────────────────┐
                                 │  user-api :8888│  │ product-api:8889│
                                 │  登录/注册/JWT │  │ 商品/分类 + 管理 │
                                 │  (go-zero)     │  │  (go-zero)      │
                                 └───────┬────────┘  └────────┬─────────┘
                                         │                  │
                                         └────────┬─────────┘
                                                  ▼
                                         ┌────────────────┐
                                         │   MySQL 9.x    │
                                         │  user_db /     │
                                         │  shop_db       │
                                         └────────────────┘
```

- **跨服务鉴权**：`user-api` 签发 JWT（带 `email`/`role` claims），`product-api` 用 **同一 `AccessSecret`** 校验并做 admin 网关，无需共享数据库。
- **图片**：AI 生成的商品/分类图落在前端 `web/public/uploads/products/`，构建后随 `dist/` 静态发布；API 仅存储相对路径。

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
│  └─ public/uploads/products/   # 商品图（AI 生成）
├─ scripts/
│  ├─ gen_images.py     # SenseNova 出图 + 落盘 + manifest
│  └─ test_api.py       # 后端 E2E 测试
├─ start-dev.bat        # 一键启动开发环境（Windows）
└─ README.md
```

---

## 环境要求

- Go 1.21+（本机 1.26.5）
- Node 18+（本机 22.22.2）
- MySQL 8/9（本机 9.7.1，root/123456）
- Python 3.10+（出图 / 测试脚本用）

---

## 快速开始（开发模式）

1. 启动 MySQL，并建库灌种（只需一次）：
   ```bash
   mysql -uroot -p < product-api/product.sql
   mysql -uroot -p < product-api/seed.sql
   ```
2. 双击 `start-dev.bat`（或手动）：
   ```bash
   cd user-api   && go run .      # :8888
   cd product-api && go run .     # :8889
   cd web        && npm install && npm run dev   # :5173
   ```
3. 浏览器打开 http://localhost:5173

**默认管理员账号**：`admin@example.com` / `Admin123`
（在 `user-api/etc/user-api.yaml` 与 `product-api/etc/product-api.yaml` 的 `Auth.AdminEmails` 中保持一致；JWT 中的 `role=admin` 由该白名单推导。）

进入后台：登录后点右上角 **Admin**，或访问 `/admin`（分类管理 / 商品管理）。

---

## 主要功能

**商城（公开）**
- 首页：Hero Banner + 分类导航 + 精选推荐 + 新品上架
- 分类页：按分类筛选、排序（最新 / 价格升降）、分页
- 商品详情：主图 + 图集缩略图、价格、库存、描述
- 搜索：关键词全文检索，结果分页
- 询价单（wishlist）：纯前端 localStorage，可一键邮件发送给销售
- 多语言：右上角 EN / 中文 切换，UI 文案即时切换
- 账户中心：登录态、邮箱展示、管理员入口

**管理后台（需 admin）**
- 分类管理：增删改查
- 商品管理：增删改查（分类、价格、库存、精选、图集）
- 列表复用公开接口，写接口走 `/api/admin/*` 并由 JWT 守卫

---

## 构建与上线（生产）

前端产物为纯静态文件，后端为两个 Go 二进制 + MySQL。推荐用 Nginx 反代：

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

数据库密码、JWT `AccessSecret` 等务必在生产环境改为强随机值，并通过环境变量注入（`user-api` 已支持 `conf.UseEnv()`）。

---

## 商品图生成

```bash
python scripts/gen_images.py    # 读取 SenseNova token，生成 hero+6 品类+8 商品图
```
图会下载到 `web/public/uploads/products/`，并写 `manifest.json`。换图后重新 `npm run build` 即可。

---

## 当前范围与后续可扩展

- ✅ 已做：商品展示全链路（后端 + 前端 + 图 + 文档 + 启动脚本）
- ⏸️ 暂未做（已预留能力位）：购物车、下单、真实支付、物流、优惠券
- 🌐 登录 / 注册页当前为中文，可后续接入 i18n 双语
- 🔒 生产部署需替换密钥、加 HTTPS、加限流与 WAF
