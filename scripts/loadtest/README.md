# loadtest — 零依赖 HTTP 并发压测工具

> 位置：`scripts/loadtest/loadtest.py`
> 用途：对本项目的 `product-api` / `user-api` 做本地并发压测，验证改造后的承载力。
> 特点：**纯 Python 标准库、无需安装任何依赖、keep-alive 长连接、单 URL 与场景批量两种模式、多进程（-P）突破单进程吞吐天花板。**

---

## 1. 环境要求

- Python 3.8+（本机开发用 3.13，无需额外包）
- 被压测的服务已在本地运行（见第 5 节）

不需要 `pip install` 任何东西——这是刻意保持「零依赖」，clone 下来就能跑。

---

## 2. 快速开始

### 2.1 单 URL 压测（最常用）

```bash
# 压测商品列表接口，100 并发、持续 10 秒
python scripts/loadtest/loadtest.py http://127.0.0.1:8889/api/products -c 100 -d 10
```

输出示例（Markdown 表格）：

```
| 场景 | 方法 | 并发 | 请求数 | 错误 | 吞吐(RPS) | p50(ms) | p95(ms) | max(ms) | mean(ms) | 状态码分布 |
|---|---|---|---|---|---|---|---|---|---|---|
| round-1 | GET | 100 | 32705 | 0 | 3069.0 | 25.8 | 78.0 | 190.0 | 18.3 | {'200': 32705} |
```

### 2.2 场景批量压测（一次压多个端点）

```bash
# 按预置场景文件串行压 5 个公共只读端点，自动冷却
python scripts/loadtest/loadtest.py --scenario scripts/loadtest/scenarios.example.json
```

场景文件里已预置 `product-api` 的公共只读端点（`/api/home`、`/api/categories`、
`/api/products`、`/api/products?keyword=mug`、`/api/products/1`）。

### 2.3 多进程模式（突破单 Python 进程的吞吐天花板）⭐

**为什么需要它**：单个 Python 进程因为 GIL + 与被压服务抢同一台机器的 CPU，
自身就有吞吐上限。实测在本地（i7-12700H）压 `product-api` 时，**单进程最多约
5000 RPS**，但并行开多个进程就能翻倍——这说明瓶颈在「压测客户端」而非「你的服务 /
硬件」。

```bash
# 4 个进程、每进程 200 并发 = 800 有效并发（本机实测 ≈ 1 万 RPS）
python scripts/loadtest/loadtest.py http://127.0.0.1:8889/api/products -c 200 -P 4 -d 10

# 场景模式同样支持 -P
python scripts/loadtest/loadtest.py --scenario scripts/loadtest/scenarios.example.json -P 4
```

- `-c` 是**每进程**的并发数；`-P` 是并行进程数；**有效总并发 = `c × P`**（表格里的
  「并发」列会显示 `400 ×4进程` 这样的字样）。
- 父进程会 spawn `P` 个子进程，各自跑一轮压测并把 JSON 结果回传，父进程合并计数、
  重算延迟分位与吞吐（吞吐 = 总成功数 / 父进程实测墙钟时间）。
- 进程越多，压测机自身 CPU 占用越高；想逼出服务端**真实**上限，要么多开进程，要么用
  独立压测机 / 专业工具（wrk、hey、vegeta）。

#### 本地实测扩展性（同一台机器、Redis 命中模式、列表接口）

| 有效并发 | 进程数 `-P` | 吞吐(RPS) | 对比 P=1 |
|---|---|---|---|
| 100 | 1 | 5284 | — |
| 200 | 2 | 8126 | +54% |
| 400 | 4 | 10109 | +91% |

> 全程零错误；p50 仅从 17ms 缓升到 34ms，说明服务端仍有余量。这正好印证：单进程
> 数字是「测量工具的天花板」，不是「系统的天花板」。

---

## 3. 全部参数

| 参数 | 简写 | 默认值 | 说明 |
|---|---|---|---|
| `url` | — | — | 目标 URL（与 `--scenario` 二选一） |
| `--scenario` | `-S` | — | 场景 JSON 文件路径（批量多端点） |
| `--concurrency` | `-c` | `50` | **每进程**并发数（同时发起的请求数）；`-P>1` 时总有效并发 = `c × P` |
| `--processes` | `-P` | `1` | 并行进程数；多进程突破单 Python 进程的 GIL / 同机 CPU 瓶颈（见 2.3 节） |
| `--duration` | `-d` | `10` | 单轮压测时长（秒） |
| `--method` | `-X` | `GET` | HTTP 方法 |
| `--header` | `-H` | — | 请求头，可重复；格式 `Key: Value`（如鉴权 `Authorization: Bearer xxx`） |
| `--body` | `-B` | — | 请求体字符串（POST/PUT 用） |
| `--body-file` | — | — | 从文件读取请求体（POST/PUT 用） |
| `--rounds` | `-r` | `1` | 压测轮数（多轮之间自动冷却） |
| `--warmup` | — | `0` | 预热时长（秒），不计入统计，让连接池/缓存进入稳态 |
| `--cooldown` | — | `3` | 轮间/用例间冷却（秒） |
| `--timeout` | — | `10` | 单请求超时（秒） |
| `--json` | — | — | 把报告写成 JSON 文件（便于存档/对比） |
| `--quiet` | `-q` | — | 只输出 JSON，不打印表格（适合脚本调用） |
| `--version` | — | — | 打印版本号 |

---

## 4. 场景文件格式

场景文件是 JSON，结构如下：

```json
{
  "base_url": "http://127.0.0.1:8889",
  "global": {
    "concurrency": 100,
    "duration": 10,
    "method": "GET",
    "cooldown": 4,
    "timeout": 10,
    "warmup": 2
  },
  "cases": [
    { "name": "首页 home", "path": "/api/home" },
    { "name": "商品列表", "path": "/api/products" },
    { "name": "商品详情", "path": "/api/products/1" }
  ]
}
```

- `base_url`：所有 case 的 URL 前缀（末尾的 `/` 会自动归一化）。
- `global`：全局默认；每个 case 可单独覆盖 `method`、`concurrency`、`duration`、
  `headers`、`body`、`body_file`。
- `cases[].path`：相对 `base_url` 的路径（自动拼成 `base_url + path`）。

### 压测写路径（需鉴权）示例

管理端接口（如创建商品）需要 JWT。先用账号登录拿到 token，再放进取参：

```json
{
  "base_url": "http://127.0.0.1:8889",
  "global": { "concurrency": 20, "duration": 10, "method": "POST", "cooldown": 4 },
  "cases": [
    {
      "name": "创建分类(需鉴权)",
      "path": "/api/admin/categories",
      "headers": ["Content-Type: application/json", "Authorization: Bearer <你的token>"],
      "body": "{\"name\":\"压测分类\",\"slug\":\"bench\",\"sort\":99}"
    }
  ]
}
```

> 提示：token 可通过 `scripts/test_api.py` 的登录流程获取，或自己用 curl 调 `/api/users/login`。

---

## 5. 本机复现步骤（product-api 为例）

压测前需先拉起依赖（MySQL 必起；Redis 可选，不装则自动降级到 DB）：

```bash
# 1) 启动 MySQL（非 Windows 服务，手动拉；本机已配置 max_connections=500）
cd C:/servers/mysql/mysql-9.7.1-winx64/bin
./mysqld.exe

# 2) 启动 product-api（用编译好的二进制，启动快、压测数字更准）
cd C:/myAI/go_pro/product-api
./product-api.exe -f etc/product-api.yaml
# 没编译就回退：go run product.go     （但压测请用编译产物）

# 3) 跑压测（另开终端）
python scripts/loadtest/loadtest.py --scenario scripts/loadtest/scenarios.example.json
```

### 改造前后的对照参考

| 并发 | 改造前 | 改造后（MySQL max_connections=500 + 连接池封顶 120 + Redis 缓存旁路） |
|---|---|---|
| 100 | 863 RPS，0% 错误 | 3069 RPS，0% 错误 |
| 150 | **52% 错误（连接耗尽崩溃）** | 2705 RPS，0% 错误 |
| 200 | 未达（已崩） | 2486 RPS，0% 错误 |

> 注：上表是纯 DB 降级模式（未装 Redis）下的成绩；装上 Redis 后读路径命中缓存还能更高。

---

## 6. 结果指标怎么看

| 指标 | 含义 |
|---|---|
| `请求数` | 这一轮成功 + 失败的请求总数 |
| `错误` | 非 2xx/3xx 响应 + 连接/超时异常的总和（**0 即达标**） |
| `吞吐(RPS)` | 每秒成功请求数 = 成功数 / 实际耗时 |
| `p50 / p95 / max (ms)` | 延迟中位数 / 95 分位 / 最大值；p95 更贴近真实用户体验 |
| `状态码分布` | 各 HTTP 状态码计数；`ERR` 表示连接失败或超时 |

判断标准：**错误为 0 且 RPS 随并发平滑下降（而非断崖式崩）即为健康**——
连接池封顶后高并发下吞吐会略降，但用「排队」换「稳定」，不再打垮 MySQL。

---

## 7. 常见问题（踩坑记录）

### 7.1 高并发下显示大量错误，但服务端日志全是 200？

这是**压测脚本自身的锅**，不是服务瓶颈。早期版本每请求新建一条 TCP 短连接，
在 `localhost` 100+ 并发时会把客户端临时端口（ephemeral ports）耗尽，`connect`
失败被误算成服务端错误。

**修复**：本工具已改用 `http.client` 持久连接 + `Connection: keep-alive`，
连接数锁定为并发数，从根本上消除客户端端口瓶颈。用本工具复测即见真实零错误。

### 7.2 端口被上次遗留进程占用，服务起不来

```bash
# 查占用 8889 的进程（git-bash 下 taskkill 需双斜杠绕过 MinGW 改写）
netstat -ano | grep ':8889'
taskkill //F //PID <PID>
```

### 7.3 返回 500 且延迟 3 秒？

说明 Redis 没装且缓存层未做降级。本项目 `product-api` 的缓存旁路已做优雅降级：
启动 Ping 探活失败即标记 `disabled`，之后所有读请求零成本短路回 DB，不会卡请求。
确认 `product-api/internal/cache/cache.go` 的 `disabled` 短路逻辑在位即可。

### 7.4 单进程压测只有 ~5000 RPS，是不是我机器太弱？

**不是机器弱**（本项目本地是 i7-12700H 14 核 20 线程 + 32GB），是**单个 Python
压测进程自身到顶了**：Python 受 GIL 限制，且压测机与被压服务挤在同一台机器抢 CPU。
受控验证：并行开 2 个进程吞吐从 ~5000 直接到 ~8100，开 4 个到 ~10000——服务端远没
吃饱（系统负载峰值才 76%）。**解决：加 `-P` 多开进程**（见 2.3 节），或换独立压测机 /
wrk 等专业工具。

---

## 8. 输出报告存档

```bash
# 把结果写成 JSON，便于跨次对比 / 入库
python scripts/loadtest/loadtest.py http://127.0.0.1:8889/api/products -c 150 -d 10 \
    --json reports/loadtest-150.json
```
