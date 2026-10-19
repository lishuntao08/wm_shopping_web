# 前端规范 · Vue3 (`web/`)

本文件是 `go_pro` 前端子项目的开发约定。AI 或协作者参与前端开发时，必须先遵循本规范，避免跑偏。

## 0. 本地运行（快速开始）

**完整流程**（三层都要起，缺一不可）：

| 层 | 启动方式 | 端口 | 说明 |
|---|---|---|---|
| MySQL | `C:\servers\mysql\mysql-9.7.1-winx64\bin\mysqld.exe` | 3306 | **必须先起**，否则商品/订单接口 500；非 Windows 服务，每次开机需手动拉起 |
| user-api | `cd user-api && go run .` | 8888 | 登录 / 注册 / JWT |
| product-api | `cd product-api && go run .` | 8889 | 商品 / 购物车 / 订单 / 支付 / 后台 |
| web（本文档） | `cd web && npm install && npm run dev` | 5173 | 首次需 `npm install`，之后只需 `npm run dev` |

打开浏览器访问 **http://localhost:5173**。

**一键方式**（推荐）：在仓库根目录双击 `start-dev.bat`，会自动拉起 user-api / product-api / web 三个服务（MySQL 仍需手动先起）。

**默认管理员账号**：`admin@example.com` / `Admin123`（登录后访问 `/admin` 进入后台）。

**Vite 代理分流**（`vite.config.ts`，开发跨域靠它）：
- `/api/admin`、`/api/cart`、`/api/orders`、`/api/inquiries`、`/api/contact`、`/api/categories`、`/api/home`、`/api/products` → **product-api (8889)**
- 其余 `/api` → **user-api (8888)**
- 新增接口若走新前缀，必须显式加代理条目（列在兜底 `/api` 之前），否则会落到 8888 导致 404

**常见坑**：
- 页面能开但接口 500 → MySQL 没起。
- 接口 404 → 新接口前缀没在 `vite.config.ts` 配代理分流。
- 后端改了代码需重启对应服务才生效（`go run .` 会退出，重跑即可）。

## 1. 技术栈基线

| 类别 | 选型 | 说明 |
|------|------|------|
| 框架 | Vue 3 | 仅用 **Composition API + `<script setup>`**，禁用 Options API |
| 构建 | Vite | dev server / 打包 |
| 语言 | TypeScript | `strict: true` |
| 状态 | Pinia | 替代 Vuex；按模块拆分 store |
| 路由 | Vue Router 4 | |
| HTTP | Axios 或原生 fetch | 统一封装于 `src/utils/request.ts` |
| 工具 | VueUse（可选） | 组合式工具库 |
| 组件库 | 待定 | Element Plus / Naive UI 等，引入前先确认 |

## 2. 目录结构约定

```
web/
  src/
    api/          # 后端接口封装（按模块拆分：user.ts 对应 go-zero user-api）
    assets/       # 静态资源
    components/   # 通用组件（PascalCase）
    composables/  # 组合式函数（useXxx）
    router/       # 路由配置
    stores/       # Pinia stores（按模块）
    types/        # TS 类型（与后端 DTO 对齐）
    utils/        # 工具（request 封装、错误处理、token 存储）
    views/        # 页面级组件（按路由拆分）
    App.vue
    main.ts
  .env.development
  .env.production
  index.html
  vite.config.ts
  package.json
  tsconfig.json
```

新增功能遵循：`api/` 建接口封装 → `types/` 补类型 → `stores/` 或 `composables/` 处理逻辑 → `views/` 页面使用。

## 3. 代码风格（硬规则）

- 所有组件一律 `<script setup lang="ts">`，使用 Composition API。
- 组件名 PascalCase，文件名 kebab-case（如 `UserList.vue`）。
- 变量 / 函数 camelCase；类型 / 接口 PascalCase。
- 事件处理函数命名 `handleXxx`；响应式用 `ref` / `reactive`，解构注意失去响应式时用 `toRefs`。
- 不使用 `any`（确有必要时加 `// TODO 待收窄类型` 注释）。
- 不混用 Options API 与 Composition API。

## 4. 与后端 go-zero `user-api` 对接

- **API base**：开发环境经 Vite proxy，`VITE_API_BASE=/api` 代理到 `http://localhost:8888`；生产由部署决定。
- **鉴权**：登录接口拿 JWT（`accessToken`），存入 Pinia + `localStorage`；`request` 拦截器自动附加 `Authorization: Bearer <token>`。
- **错误码**：对齐后端 `user-api/API.md` 的错误码（如 1001 参数错误、1002 未授权、1003 资源不存在）。统一在 `utils/request.ts` 拦截：未授权跳登录页，其余弹 toast。
- **类型对齐**：`types/user.ts` 的接口须与后端 `types`（RegisterReq / LoginReq / CreateUserReq / User 等）字段一致。
- 不在前端硬编码业务错误文案，以**后端返回 message** 或统一映射为准。
- 后端契约变更时，先改 `user-api` 并同步更新 `web/types` 与 `web/api`。

## 5. 环境配置

- 所有暴露给前端的变量必须以 `VITE_` 前缀写在 `.env.*`。
- 密钥不进仓库；`.env.local` / `.env.*.local` 加入 `.gitignore`。
- 开发跨域用 Vite `server.proxy` 解决，不在前端写死后端地址。

## 6. 防跑偏要点

- 改动始终遵循本规范；引入与基线冲突的重型依赖前先确认。
- 与后端契约不符时，以 `go-zero user-api` 的 `API.md` 为唯一准绳。
- 不确定某个 API 的用法时，优先通过 **Vue Docs MCP**（`vue-docs`）查官方文档，而非凭训练数据猜测。
