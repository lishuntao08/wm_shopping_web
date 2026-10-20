# 缩写名词速查表（Glossary）

> 本文档汇总本项目（go-zero 后端 + 压测工具）对话与文档中出现的缩写、名词与指标含义。
> 版式统一为：**缩写 → 全称 → 中文含义 → 说明/举例**。

---

## 一、压测与性能指标

| 缩写 | 全称 | 中文含义 | 说明 / 举例 |
|------|------|----------|-------------|
| **RPS** | Requests Per Second | 每秒请求数 | 吞吐量核心指标。10109 RPS = 平均每秒成功处理约 1 万个请求。 |
| **QPS** | Queries Per Second | 每秒查询数 | 常与 RPS 混用，偏「查询类」接口；本项目统一用 RPS 表述。 |
| **TPS** | Transactions Per Second | 每秒事务数 | 带「事务」语义的吞吐（如一次下单含多步 DB 操作算 1 个事务）。 |
| **p50** | 50th Percentile | 第 50 百分位延迟 | 一半请求比这快。如 p50=34ms 表示 50% 请求 ≤34ms。 |
| **p95** | 95th Percentile | 第 95 百分位延迟 | 95% 请求比这快，反映「绝大多数用户体验」。 |
| **p99** | 99th Percentile | 第 99 百分位延迟 | 99% 请求比这快，衡量「长尾 / 最慢那拨」体验。 |
| **ms** | Millisecond | 毫秒 | 时间单位，1ms = 1/1000 秒。延迟通常用 ms 表示。 |
| **error%** | Error Rate | 错误率 | 失败请求占比。0% 表示全部成功。 |
| **并发 (c)** | Concurrency | 并发数 | 同一时刻「在途」未完成的请求数量（压测 `-c` 参数）。 |
| **吞吐** | Throughput | 吞吐量 | 单位时间处理量，本项目即 RPS。 |
| **延迟** | Latency | 延迟 / 响应时间 | 单个请求从发出到收到响应的耗时。 |
| **拐点** | Knee Point | 性能拐点 | 加压到某点后 RPS 不再涨、延迟陡升，即系统瓶颈点。 |
| **ramp-up** | Ramp-up | 渐进加压 | 逐步提升并发数找拐点的压测方式（待做项）。 |

---

## 二、缓存与数据库

| 缩写 | 全称 | 中文含义 | 说明 / 举例 |
|------|------|----------|-------------|
| **Redis** | Remote Dictionary Server | 内存键值数据库 | 本项目用作缓存层（旁路缓存 Cache-aside）。 |
| **MySQL** | 无（原名 My + SQL） | 关系型数据库 | 本项目主存储，端口 3306。 |
| **DB** | Database | 数据库 | 泛指数据存储（本文中常指 MySQL）。 |
| **SQL** | Structured Query Language | 结构化查询语言 | 操作关系型数据库的标准语言。 |
| **SQLX** | SQL eXtended | SQL 扩展库 | go-zero 用的数据库访问层（sqlx 驱动）。 |
| **TTL** | Time To Live | 生存时间 | 缓存有效期。如 `TTL=60s` 表示缓存写入 60 秒后过期。 |
| **Cache-aside** | — | 旁路缓存模式 | 读：查缓存→未命中查 DB→写回缓存；写：更新 DB→失效缓存。 |
| **命中 (hit)** | Cache Hit | 缓存命中 | 请求直接从 Redis 取到数据，未打到 DB。 |
| **未命中 (miss)** | Cache Miss | 缓存未命中 | 缓存无数据，回源查 DB。 |
| **连接池** | Connection Pool | 连接池 | 复用 DB 连接，避免反复建连。本项目 `SetMaxOpenConns(120)` 封顶。 |
| **GLOBAL** | SET GLOBAL | 全局动态参数 | `SET GLOBAL max_connections=500` 即时生效（重启后需 my.ini 持久化）。 |

---

## 三、后端技术栈（go-zero 生态）

| 缩写 | 全称 | 中文含义 | 说明 / 举例 |
|------|------|----------|-------------|
| **API** | Application Programming Interface | 应用程序接口 | 前后端 / 服务间通信契约。 |
| **REST** | Representational State Transfer | 表现层状态转移 | 本项目 user-api / product-api 用的 HTTP 风格接口。 |
| **RPC** | Remote Procedure Call | 远程过程调用 | 服务间内部调用（go-zero 支持 .proto 定义）。 |
| **JWT** | JSON Web Token | JSON 网络令牌 | 登录后颁发的身份凭证，前端请求头携带。 |
| **JSON** | JavaScript Object Notation | JSON 数据格式 | 接口请求/响应体格式，压测 `--json` 落盘也用。 |
| **HTTP/HTTPS** | HyperText Transfer Protocol (Secure) | 超文本传输协议（安全） | 接口传输协议。 |
| **URL** | Uniform Resource Locator | 统一资源定位符 | 接口地址，如 `http://127.0.0.1:8889/products`。 |
| **goctl** | go control | go-zero 代码生成器 | 按 .api / .proto 契约生成代码，**禁止手写生成代码**。 |
| **go-zero** | — | Go 微服务框架 | 本项目后端框架（v1.10.3）。 |
| **Svc** | Service Context | 服务上下文 | go-zero 里注入依赖（DB、Redis、Cache）的载体。 |
| **Logic** | Business Logic | 业务逻辑层 | go-zero 里每个接口对应一个 `*logic.go` 写业务。 |

---

## 四、系统与运行环境

| 缩写 | 全称 | 中文含义 | 说明 / 举例 |
|------|------|----------|-------------|
| **GIL** | Global Interpreter Lock | 全局解释器锁 | Python 单进程并发天花板的根因，多进程可绕过。 |
| **CPU** | Central Processing Unit | 中央处理器 | 计算核心，压测时看占用判断是否到瓶颈。 |
| **PID** | Process ID | 进程号 | 杀占用端口的进程用 `taskkill //F //PID <号>`。 |
| **CLI** | Command Line Interface | 命令行界面 | 压测工具的交互方式（如 `python loadtest.py -c 100`）。 |
| **IPC** | Inter-Process Communication | 进程间通信 | 多进程压测时父/子进程汇总数据的方式。 |
| **GBK** | 国标扩展 | 中文编码（ANSI） | `start-dev.bat` 必须用 GBK+ CRLF，否则中文乱码。 |
| **ANSI** | American National Standards Institute | 此处指系统默认编码 | Windows 中文环境即 GBK（代码页 936）。 |
| **CRLF** | Carriage Return + Line Feed | 回车换行 | Windows 换行符 `\r\n`，bat 脚本必须用它。 |
| **MCP** | Model Context Protocol | 模型上下文协议 | WorkBuddy 连接器协议（如 `mcp-zero`、`vue-docs`）。 |
| **venv** | Virtual Environment | 虚拟环境 | Python 隔离依赖的沙箱目录。 |

---

## 五、常用端口速记

| 端口 | 服务 | 说明 |
|------|------|------|
| **3306** | MySQL | 关系型数据库 |
| **6379** | Redis | 缓存（默认端口，非默认需改两个 yaml） |
| **8888** | user-api | 用户服务 |
| **8889** | product-api | 商品服务 |
| **5173** | web (Vite) | 前端开发服务器 |

---

> 文档随项目演进补充。如发现未收录的缩写，欢迎让小布加进去 🌸
