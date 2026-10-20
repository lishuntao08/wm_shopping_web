# loadtest 技术设计文档

> 本文件说明 `scripts/loadtest/loadtest.py` 的设计动机、架构、统计方法与已知限制。
> 面向需要维护/扩展该工具的同学。使用方式见 `README.md`。

---

## 1. 设计动机

项目在压测 `product-api` 时发现两个真实问题：

1. **裸 urllib 短连接导致假错误**：早期脚本每个请求新建一条 TCP 连接，在 `localhost`
   高并发时耗尽客户端临时端口（ephemeral ports），`connect` 失败被误计为服务端错误，
   一度误判「改造后 100 并发反而更差」。根因是客户端瓶颈而非服务端。
2. **压测脚本缺文档、不可复用**：原脚本是位置参数 + 仅 GET 的临时文件，无法批量压多个
   端点，也无法存档对比。
3. **单进程 GIL 瓶颈**：即便解决了端口问题，单个 Python 进程受 GIL 限制、且与「被压服务」
   挤在同一台机器抢 CPU，自身仍有吞吐上限（本地约 5000 RPS）。需用**多进程模式（-P）**
   才能逼出服务端真实容量，详见第 2.5 节。

为此把压测做成**零依赖、可复用、有文档**的正规工具。

---

## 2. 整体架构

```
loadtest.py
├── main()                  # 命令行解析（argparse），模式分发；--worker 内部模式
├── run_one()               # 跑单个 case（含可选预热），组装报告（单进程）
├── run_case_multi()        # 多进程跑一个 case：spawn P 个 --worker 子进程并聚合
├── aggregate()             # 合并多进程报告：计数相加 + 延迟样本重排重算分位
├── run_scenario()          # 场景模式：遍历 cases，串行 + 冷却（自动按 -P 选单/多进程）
├── _bench()                # 核心压测一轮（线程池 + keep-alive），返回含 lat_samples
├── build_target()          # URL 拆解 host/port/path/is_https
├── parse_headers()         # "Key: Value" -> dict
├── strip_samples()         # 剔除原始延迟样本，产出干净报告
└── print_report_*()        # Markdown 表格输出
```

两种运行模式：

- **单 URL 模式**：`loadtest.py <url> [选项]`，直接 `_bench` 跑 `rounds` 轮。
- **场景模式**：`loadtest.py --scenario file.json`，读取 JSON，对每个 case 构造完整
  URL 后 `run_one`（单进程）或 `run_case_multi`（多进程），case 之间按 `cooldown` 冷却，
  最后汇总打印。

### 2.5 多进程模式（突破单进程吞吐天花板）

单 Python 进程受 GIL 限制，且与「被压服务」挤在同一台机器抢 CPU，自身就有 RPS 上限。
`-P/--processes` 多进程模式用于突破它。

**架构**：

- 父进程解析参数后，对每次压测 spawn `P` 个子进程；每个子进程以 `--worker` 内部模式
  运行（仅跑一轮 `_bench` 并把 JSON 结果打到 stdout 后退出）。
- 父进程用 `subprocess.Popen` 并发拉起全部 worker，`communicate()` 收集各自 JSON，再经
  `aggregate()` 合并：计数直接相加；延迟样本合并后重排重算 p 分位；**吞吐 = 总成功数 /
  父进程实测墙钟**（各 worker 并发执行，墙钟≈单轮时长，而非各进程时长累加）。
- 有效总并发 = `-c（每进程并发）× -P（进程数）`，表格「并发」列显示 `400 ×4进程` 字样。

**关键实现细节**：

- `--worker` 用 `argparse.SUPPRESS` 隐藏，不出现在 `--help`，属内部契约。
- worker 以子进程 list 形式传参（`-H`/`-B` 安全传递，不经 shell），规避引号与注入问题。
- worker 的 stderr 重定向到 `DEVNULL`，仅 stdout 的 JSON 被父进程消费；若某 worker 崩溃，
  父进程会告警并仍聚合其余结果（数字可能偏低，但不会整体失败）。
- `lat_samples` 原始延迟样本仅在 worker→父进程传输时携带，最终写 `--json` 前经
  `strip_samples()` 剔除，保持报告干净。

**受控实验证据**（同机 i7-12700H，Redis 命中模式，列表接口）：

| 有效并发 | `-P` | 吞吐(RPS) | 对比 P=1 |
|---|---|---|---|
| 100 | 1 | 5284 | — |
| 200 | 2 | 8126 | +54% |
| 400 | 4 | 10109 | +91% |

吞吐随进程数近似线性增长、全程零错误、系统负载峰值仅 76%——证明服务端远未饱和，
单进程数字是「测量工具的天花板」而非「系统的天花板」。

---

## 3. 核心设计：keep-alive 长连接

```python
headers.setdefault("Connection", "keep-alive")

def worker():
    conn = make_conn()          # 每个 worker 一条长连接
    while not stop:
        conn.request(method, path, body=body, headers=headers)
        resp = conn.getresponse()
        _ = resp.read()         # 必须读尽 body，连接才能复用
        ...
```

设计要点：

- **每 worker 一条连接，循环复用**：连接数 = 并发数，不会因短连接风暴耗尽端口。
- **必须 `resp.read()`**：`http.client` 只有读完响应体才能复用底层 socket，
  否则下次 `request` 会报连接已关闭。
- **5xx 后重建连接**：服务端 5xx 后可能已关闭连接，主动 `close()` 重建避免后续请求全失败。
- **异常自愈**：连接异常时计数、关闭、重建，单条失败不影响整体压测。

---

## 4. 统计方法

```python
with ThreadPoolExecutor(max_workers=concurrency) as ex:
    for _ in range(concurrency):
        ex.submit(worker)
    time.sleep(duration)        # 持续压 duration 秒
    stop = True
```

- **吞吐 RPS** = 成功请求数 / 实际耗时（`time.time()` 首尾差）。
- **延迟样本**：仅记录 2xx/3xx 的成功请求耗时（`perf_counter()` 高精度），单位为毫秒。
- **分位数**：把延迟数组排序后取 `lat[n//2]`（p50）、`lat[int(n*0.95)]`（p95）、
  `lat[int(n*0.99)]`（p99）；空样本时归零。
- **状态码分布**：`status_counts` 记录每个 HTTP 状态码出现次数，`ERR` 表示连接/超时异常。
- **错误数** = 总请求数 − 成功请求数（含非 2xx/3xx 与 `ERR`）。

> 注意：延迟基于「成功请求」，因此高错误率时 p 分位会偏向幸存请求，
> 判读结果时务必结合 `错误` 与 `状态码分布` 字段。

---

## 5. 预热与冷却

- **预热（warmup）**：先以同样配置跑 `warmup` 秒并丢弃结果，让连接池建连、Go 服务端
  JIT/GC、以及本项目 Redis 缓存旁路（首请求 miss 后回写）进入稳态，避免冷启动污染数据。
- **冷却（cooldown）**：多轮/多 case 之间 `sleep(cooldown)`，让上一段的连接与 MySQL 连接
  池回收，避免上轮残留导致下轮出现假崩溃（曾因此误判过服务瓶颈）。

---

## 6. 场景文件协议

```json
{
  "base_url": "http://127.0.0.1:8889",
  "global": { "concurrency": 100, "duration": 10, "method": "GET",
              "cooldown": 4, "timeout": 10, "warmup": 2 },
  "cases": [
    { "name": "...", "path": "/api/x",
      "method": "POST", "headers": ["K: V"], "body": "{...}" }
  ]
}
```

解析规则（`run_scenario`）：

- `url = base_url.rstrip("/") + (path if path.startswith("/") else "/" + path)`
- case 缺字段时回退 `global`；`global` 缺字段时回退 CLI 默认值。
- `body` 若是字符串，发送前 `.encode("utf-8")`；`body_file` 优先从文件读取。

---

## 7. 已知限制

1. **客户端单机瓶颈**：本工具为单机压测，RPS 上限受限于本机 CPU/网络栈。单进程约 5000 RPS；
   可用 `-P` 多进程提升（见 2.5 节），但仍与被压服务抢同一台机器 CPU。要更高压力或准确
   容量评估，应使用**独立压测机**或专业工具（wrk / hey / vegeta / k6 集群）。
2. **线程模型**：依赖 `ThreadPoolExecutor`，GIL 下适合 I/O 密集的 HTTP 压测；
   纯计算密集场景不适用。
3. **统计精度**：延迟基于 `perf_counter`，p 分位为简单排序取位，非插值估算；
   样本量足够时差异可忽略。
4. **报告为进程内聚合**：不做实时流式展示，单轮时长建议 ≤ 60s，避免内存堆积过大。
5. **HTTPS 自签证书**：`HTTPSConnection` 未关闭证书校验，压测自签 HTTPS 需另行处理。

---

## 8. 与 go-zero 服务集成说明

本项目两个服务：

| 服务 | 端口 | 公共只读端点（可直接压） | 需鉴权端点 |
|---|---|---|---|
| `product-api` | 8889 | `/api/home`、`/api/categories`、`/api/products`、`/api/products/{id}` | `/api/admin/*` |
| `user-api` | 8888 | 无纯公开端点（登录/注册为写） | `/api/users/*` |

压测读路径前请确保：

- MySQL 已启动（本机 `max_connections=500` 已配置并 `SET GLOBAL` 生效）。
- `product-api` 用编译产物 `./product-api.exe -f etc/product-api.yaml` 启动；
  Redis 未装时缓存层自动降级到 DB，不影响压测。
- 写路径（如 `/api/admin/categories`）需先在 `Authorization` 头带 JWT，
  见 `README.md` 第 4 节示例。

---

## 9. 扩展方向（待作者确认）

- [x] **多进程模式 `-P`**：已落地（见 2.5 节），突破单进程 GIL 瓶颈。
- [ ] 支持从环境变量注入 `base_url`，便于 CI 传入不同部署地址。
- [ ] 增加 `--ramp-up` 渐进加压，观察拐点而非恒定并发。
- [ ] 报告增加按状态码分桶的延迟分布（目前仅总量 p 分位）。
- [ ] 可选接入 `matplotlib` 生成延迟直方图（需放宽零依赖约束）。
