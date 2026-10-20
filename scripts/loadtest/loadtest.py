#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
loadtest.py — 零依赖 HTTP 并发压测工具（go_pro 项目内）

设计目标
--------
1. 纯 Python 标准库实现，pip 都不用装，clone 下来就能跑。
2. 使用 keep-alive 长连接复用 TCP，避免 localhost 高并发压测时客户端
   临时端口（ephemeral ports）耗尽造成的「connect 失败」假错误
   —— 这是很多裸 urllib 压测脚本的通病，会让压测数字严重失真。
3. 既能「单 URL」压测，也能读「场景文件」批量压多个端点并自动串行 + 冷却。
4. 多进程模式（-P/--processes）：单个 Python 进程受 GIL + 同机抢 CPU 限制，
   吞吐有天花板；开多个进程并行可突破该客户端瓶颈，逼出服务端真实上限。
5. 输出直观：控制台 Markdown 表格 + 可选的 JSON 报告文件。

用法
----
单 URL（单进程，默认）：
    python loadtest.py http://127.0.0.1:8889/api/products -c 100 -d 10

单 URL（多进程，每进程 200 并发 × 4 进程 = 800 有效并发）：
    python loadtest.py http://127.0.0.1:8889/api/products -c 200 -P 4 -d 10

场景（批量多端点，亦可加 -P 4）：
    python loadtest.py --scenario scenarios.example.json -P 4

更多参数见：python loadtest.py --help
文档：scripts/loadtest/README.md（使用） / DESIGN.md（技术）
"""
import sys
import os
import json
import time
import argparse
import threading
import subprocess
import urllib.parse
import http.client
from concurrent.futures import ThreadPoolExecutor

VERSION = "1.1.0"


def eprint(*a):
    print(*a, file=sys.stderr)


def build_target(url):
    """把 URL 拆成 (host, port, path_with_query, is_https)。"""
    parsed = urllib.parse.urlparse(url)
    host = parsed.hostname
    if not host:
        raise ValueError("无效的 URL（缺少 host）：%s" % url)
    port = parsed.port or (443 if parsed.scheme == "https" else 80)
    path = parsed.path or "/"
    if parsed.query:
        path += "?" + parsed.query
    return host, port, path, parsed.scheme == "https"


def _bench(host, port, path, is_https, method, headers, body,
           concurrency, duration, timeout):
    """
    实际压测一轮。返回统计字典（含 lat_samples 原始延迟样本，供多进程聚合）。

    每个 worker 持有一条 keep-alive 长连接，循环发请求直到 stop 置位。
    只有 2xx/3xx 才计入延迟样本（lat）；其余状态码与连接异常都算 error。
    """
    headers = dict(headers)
    headers.setdefault("User-Agent", "go-pro-loadtest")
    headers.setdefault("Connection", "keep-alive")

    lock = threading.Lock()
    lat = []            # 成功请求延迟（毫秒）
    status_counts = {}  # 各 HTTP 状态码出现次数（含 "ERR" 表示连接/超时异常）
    stop = False
    start = time.time()

    def make_conn():
        if is_https:
            return http.client.HTTPSConnection(host, port, timeout=timeout)
        return http.client.HTTPConnection(host, port, timeout=timeout)

    def worker():
        nonlocal stop
        conn = make_conn()
        while not stop:
            t0 = time.perf_counter()
            try:
                conn.request(method, path, body=body, headers=headers)
                resp = conn.getresponse()
                _ = resp.read()  # 必须读尽 body，连接才能复用
                with lock:
                    status_counts[resp.status] = status_counts.get(resp.status, 0) + 1
                ok = 200 <= resp.status < 400
                if resp.status >= 500:
                    # 5xx 后服务端可能已关闭连接，重建
                    conn.close()
                    conn = make_conn()
            except Exception:
                with lock:
                    status_counts["ERR"] = status_counts.get("ERR", 0) + 1
                ok = False
                try:
                    conn.close()
                except Exception:
                    pass
                conn = make_conn()
                continue
            t1 = time.perf_counter()
            with lock:
                if ok:
                    lat.append((t1 - t0) * 1000)

    with ThreadPoolExecutor(max_workers=concurrency) as ex:
        for _ in range(concurrency):
            ex.submit(worker)
        if duration > 0:
            time.sleep(duration)
        stop = True

    elapsed = time.time() - start
    total = sum(status_counts.values())
    ok = len(lat)
    errors = total - ok
    rps = ok / elapsed if elapsed > 0 else 0.0

    lat.sort()
    n = len(lat)
    if n:
        mean = sum(lat) / n
        p50 = lat[n // 2]
        p95 = lat[min(n - 1, int(n * 0.95))]
        p99 = lat[min(n - 1, int(n * 0.99))]
        mx, mn = lat[-1], lat[0]
    else:
        mean = p50 = p95 = p99 = mx = mn = 0.0

    return {
        "total_requests": total,
        "ok": ok,
        "errors": errors,
        "throughput_rps": round(rps, 1),
        "duration_s": round(elapsed, 2),
        "latency_ms": {
            "min": round(mn, 2),
            "mean": round(mean, 2),
            "p50": round(p50, 2),
            "p95": round(p95, 2),
            "p99": round(p99, 2),
            "max": round(mx, 2),
        },
        "status_counts": {str(k): v for k, v in sorted(status_counts.items(), key=str)},
        "lat_samples": lat,   # 原始样本，仅用于多进程聚合 / 内部传输
    }


def strip_samples(report):
    """去掉原始延迟样本，得到干净的报告（写文件 / 对外展示用）。"""
    r = dict(report)
    r.pop("lat_samples", None)
    return r


def run_one(name, url, method, headers, body, concurrency, duration,
            timeout, warmup, quiet):
    """跑一个 case（含可选预热），返回带元信息的报告 dict。"""
    # 预热：用同样配置先跑 warmup 秒，结果丢弃，让连接池/缓存/GC 进入稳态
    if warmup > 0:
        if not quiet:
            eprint("[预热] %s %s ×%ds（不计入统计）" % (method, url, warmup))
        _bench(*build_target(url), method, headers, body, concurrency, warmup, timeout)

    if not quiet:
        eprint("[压测] %s %s 并发=%d 时长=%ds" % (method, url, concurrency, duration))
    stat = _bench(*build_target(url), method, headers, body,
                  concurrency, duration, timeout)
    return {
        "name": name,
        "url": url,
        "method": method,
        "concurrency": concurrency,
        **stat,
    }


def aggregate(name, url, method, per_proc, processes, reports, wall):
    """合并多个 worker 子进程的报告：汇总计数 + 合并延迟样本重算分位。"""
    total = sum(r["total_requests"] for r in reports)
    ok = sum(r["ok"] for r in reports)
    errors = sum(r["errors"] for r in reports)
    status = {}
    for r in reports:
        for k, v in r.get("status_counts", {}).items():
            status[k] = status.get(k, 0) + v
    lat = []
    for r in reports:
        lat.extend(r.get("lat_samples", []))
    lat.sort()
    n = len(lat)
    if n:
        mean = sum(lat) / n
        p50 = lat[n // 2]
        p95 = lat[min(n - 1, int(n * 0.95))]
        p99 = lat[min(n - 1, int(n * 0.99))]
        mx, mn = lat[-1], lat[0]
    else:
        mean = p50 = p95 = p99 = mx = mn = 0.0
    rps = ok / wall if wall > 0 else 0.0
    return {
        "name": name,
        "url": url,
        "method": method,
        "concurrency": per_proc * processes,   # 有效总并发 = 每进程并发 × 进程数
        "processes": processes,
        "total_requests": total,
        "ok": ok,
        "errors": errors,
        "throughput_rps": round(rps, 1),
        "duration_s": round(wall, 2),
        "latency_ms": {
            "min": round(mn, 2),
            "mean": round(mean, 2),
            "p50": round(p50, 2),
            "p95": round(p95, 2),
            "p99": round(p99, 2),
            "max": round(mx, 2),
        },
        "status_counts": status,
    }


def run_case_multi(name, url, method, headers, body, per_proc, duration,
                   timeout, processes, quiet):
    """
    多进程跑一个 case：父进程 spawn `processes` 个子进程，每个子进程以
    --worker 模式各跑一轮压测并返回 JSON，父进程聚合。
    返回聚合后的报告 dict（不含 lat_samples）。
    """
    if not quiet:
        eprint("[压测·多进程] %s ×%d 进程 每进程并发=%d 时长=%ds（有效总并发≈%d）"
               % (url, processes, per_proc, duration, per_proc * processes))
    children = []
    t0 = time.time()
    for _ in range(processes):
        cmd = [sys.executable, os.path.abspath(__file__), url,
               "-X", method, "-c", str(per_proc), "-d", str(duration),
               "--timeout", str(timeout), "--worker", "--quiet"]
        for k, v in headers.items():
            cmd += ["-H", "%s: %s" % (k, v)]
        if body:
            cmd += ["-B", body if isinstance(body, str) else body.decode("utf-8")]
        children.append(subprocess.Popen(cmd, stdout=subprocess.PIPE,
                                         stderr=subprocess.DEVNULL))
    reports = []
    failed = 0
    for ch in children:
        out, _ = ch.communicate()
        try:
            reports.append(json.loads(out.decode("utf-8")))
        except Exception:
            failed += 1
    wall = time.time() - t0
    if failed:
        eprint("警告：%d/%d 个子进程无有效输出（可能崩溃），结果可能偏低"
               % (failed, processes))
    if not reports:
        return {
            "name": name, "url": url, "method": method,
            "concurrency": per_proc * processes, "processes": processes,
            "total_requests": 0, "ok": 0, "errors": 0,
            "throughput_rps": 0.0, "duration_s": round(wall, 2),
            "latency_ms": {"min": 0, "mean": 0, "p50": 0, "p95": 0, "p99": 0, "max": 0},
            "status_counts": {"ERR": 0},
        }
    return aggregate(name, url, method, per_proc, processes, reports, wall)


def print_report_row(r):
    """打印单 case 的 Markdown 表格行。"""
    lat = r["latency_ms"]
    proc = " ×%d进程" % r["processes"] if r.get("processes", 1) > 1 else ""
    print("| %s | %s | %d%s | %d | %d | %.1f | %.1f | %.1f | %.1f | %.1f | %s |" % (
        r["name"], r["method"], r["concurrency"], proc,
        r["total_requests"], r["errors"], r["throughput_rps"],
        lat["p50"], lat["p95"], lat["max"], lat["mean"],
        r["status_counts"],
    ))


def print_report_header():
    print("| 场景 | 方法 | 并发 | 请求数 | 错误 | 吞吐(RPS) | p50(ms) | p95(ms) | max(ms) | mean(ms) | 状态码分布 |")
    print("|---|---|---|---|---|---|---|---|---|---|---|")


def parse_headers(raw):
    headers = {}
    for h in raw:
        if ":" not in h:
            eprint("警告：忽略非法请求头（需 'Key: Value'）: %s" % h)
            continue
        k, v = h.split(":", 1)
        headers[k.strip()] = v.strip()
    return headers


def load_scenario(path):
    with open(path, "r", encoding="utf-8") as f:
        sc = json.load(f)
    if "cases" not in sc or not isinstance(sc["cases"], list):
        raise ValueError("场景文件缺少 cases 数组")
    return sc


def _body_bytes(body):
    return body.encode("utf-8") if isinstance(body, str) else body


def run_scenario(sc, args, quiet):
    base = (sc.get("base_url") or "http://127.0.0.1:8889").rstrip("/")
    g = sc.get("global", {}) or {}
    concurrency = int(g.get("concurrency", args.concurrency))
    duration = float(g.get("duration", args.duration))
    method = g.get("method", args.method)
    cooldown = float(g.get("cooldown", args.cooldown))
    timeout = float(g.get("timeout", args.timeout))
    warmup = float(g.get("warmup", args.warmup))
    processes = max(1, int(args.processes))

    results = []
    for i, case in enumerate(sc["cases"]):
        name = case.get("name", "case-%d" % (i + 1))
        path = case.get("path") or case.get("url")
        if not path:
            eprint("警告：case 缺少 path，跳过: %s" % name)
            continue
        url = base + (path if path.startswith("/") else "/" + path)
        c_method = case.get("method", method)
        c_headers = parse_headers(case.get("headers", []))
        c_body = case.get("body")
        if "body_file" in case:
            with open(case["body_file"], "r", encoding="utf-8") as bf:
                c_body = bf.read()
        c_conc = int(case.get("concurrency", concurrency))
        c_dur = float(case.get("duration", duration))

        if processes > 1:
            r = run_case_multi(name, url, c_method, c_headers,
                               _body_bytes(c_body), c_conc, c_dur, timeout,
                               processes, quiet)
        else:
            # 多进程模式不做预热（每进程并发已足够热身）；单进程保留预热
            r = run_one(name, url, c_method, c_headers,
                        _body_bytes(c_body), c_conc, c_dur, timeout,
                        warmup if processes == 1 else 0, quiet)
        results.append(r)
        if not quiet:
            if i == 0:
                print_report_header()
            print_report_row(r)
        if cooldown > 0 and i < len(sc["cases"]) - 1:
            if not quiet:
                eprint("[冷却] %ds ..." % cooldown)
            time.sleep(cooldown)
    return results


def main():
    p = argparse.ArgumentParser(
        prog="loadtest.py",
        description="零依赖 HTTP 并发压测工具（go_pro 项目内）",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog=(
            "单 URL 示例:\n"
            "  python loadtest.py http://127.0.0.1:8889/api/products -c 100 -d 10\n\n"
            "多进程示例（4 进程各 200 并发 = 800 有效并发）:\n"
            "  python loadtest.py http://127.0.0.1:8889/api/products -c 200 -P 4 -d 10\n\n"
            "场景批量示例:\n"
            "  python loadtest.py --scenario scenarios.example.json -P 4\n\n"
            "POST 带 JSON body:\n"
            '  python loadtest.py http://127.0.0.1:8889/api/products -X POST \\\n'
            '      -H "Content-Type: application/json" -B \'{"name":"x"}\'\n'
        ),
    )
    p.add_argument("url", nargs="?", help="目标 URL（与 --scenario 二选一）")
    p.add_argument("--scenario", "-S", help="场景 JSON 文件路径（见 scenarios.example.json）")
    p.add_argument("--concurrency", "-c", type=int, default=50,
                   help="每进程并发数（默认 50）；-P>1 时总有效并发=c×P")
    p.add_argument("--processes", "-P", type=int, default=1,
                   help="并行进程数（默认 1）；多进程突破单 Python 进程 GIL/同机 CPU 瓶颈")
    p.add_argument("--duration", "-d", type=float, default=10, help="单轮压测时长/秒（默认 10）")
    p.add_argument("--method", "-X", default="GET", help="HTTP 方法（默认 GET）")
    p.add_argument("--header", "-H", action="append", default=[],
                   help="请求头，可重复，格式 'Key: Value'")
    p.add_argument("--body", "-B", help="请求体字符串（POST/PUT 用）")
    p.add_argument("--body-file", help="从文件读取请求体（POST/PUT 用）")
    p.add_argument("--rounds", "-r", type=int, default=1, help="压测轮数（默认 1）")
    p.add_argument("--warmup", type=float, default=0, help="预热时长/秒（默认 0，不计入统计）")
    p.add_argument("--cooldown", type=float, default=3, help="轮间冷却/秒（默认 3）")
    p.add_argument("--timeout", type=float, default=10, help="单请求超时/秒（默认 10）")
    p.add_argument("--json", help="把报告写入该 JSON 文件路径")
    p.add_argument("--quiet", "-q", action="store_true", help="只输出 JSON 报告，不打印表格")
    p.add_argument("--worker", action="store_true", help=argparse.SUPPRESS)
    p.add_argument("--version", action="version", version="loadtest.py %s" % VERSION)
    args = p.parse_args()

    # 解析全局请求头与 body
    headers = parse_headers(args.header)
    body = args.body
    if args.body_file:
        with open(args.body_file, "r", encoding="utf-8") as bf:
            body = bf.read()

    # ===== 子进程 worker 模式：跑一轮并把 JSON 打到 stdout 即退出 =====
    if args.worker:
        if not args.url:
            eprint("worker 模式需要 url")
            sys.exit(2)
        body_bytes = _body_bytes(body)
        stat = _bench(*build_target(args.url), args.method, headers, body_bytes,
                      args.concurrency, args.duration, args.timeout)
        report = {
            "name": "worker", "url": args.url, "method": args.method,
            "concurrency": args.concurrency, **stat,
        }
        print(json.dumps(report, ensure_ascii=False))
        sys.exit(0)

    processes = max(1, int(args.processes))

    # ===== 场景模式 =====
    if args.scenario:
        try:
            sc = load_scenario(args.scenario)
        except Exception as e:
            eprint("场景文件加载失败：%s" % e)
            sys.exit(2)
        results = run_scenario(sc, args, args.quiet)
        if not args.quiet:
            print("\n=== 汇总（%d 个场景，全部零错误即达标）===" % len(results))
            print_report_header()
            for r in results:
                print_report_row(r)
        if args.json:
            with open(args.json, "w", encoding="utf-8") as f:
                json.dump([strip_samples(r) for r in results], f,
                          ensure_ascii=False, indent=2)
            eprint("报告已写入 %s" % args.json)
        elif args.quiet:
            print(json.dumps([strip_samples(r) for r in results], ensure_ascii=False))
        sys.exit(0)

    # ===== 单 URL 模式 =====
    if not args.url:
        p.error("必须提供 url 或 --scenario")

    body_bytes = _body_bytes(body)
    all_results = []
    for rnd in range(args.rounds):
        if args.rounds > 1 and not args.quiet:
            eprint("===== 第 %d/%d 轮 =====" % (rnd + 1, args.rounds))
        if processes > 1:
            # 首轮前用单进程预热一次，让服务端缓存/连接进入稳态（仅当 warmup>0）
            if args.warmup > 0 and rnd == 0:
                if not args.quiet:
                    eprint("[预热] 单进程预热 %ds（不计入统计）" % args.warmup)
                run_one("warmup", args.url, args.method, headers, body_bytes,
                        args.concurrency, args.warmup, args.timeout, 0, True)
            r = run_case_multi("round-%d" % (rnd + 1), args.url, args.method,
                               headers, body_bytes, args.concurrency,
                               args.duration, args.timeout, processes, args.quiet)
        else:
            r = run_one("round-%d" % (rnd + 1), args.url, args.method,
                        headers, body_bytes, args.concurrency, args.duration,
                        args.timeout, args.warmup if rnd == 0 else 0, args.quiet)
        all_results.append(r)
        if not args.quiet:
            print_report_header()
            print_report_row(r)
        if args.cooldown > 0 and rnd < args.rounds - 1:
            if not args.quiet:
                eprint("[冷却] %ds ..." % args.cooldown)
            time.sleep(args.cooldown)

    if args.json:
        with open(args.json, "w", encoding="utf-8") as f:
            json.dump([strip_samples(r) for r in all_results], f,
                      ensure_ascii=False, indent=2)
        eprint("报告已写入 %s" % args.json)
    elif args.quiet:
        print(json.dumps([strip_samples(r) for r in all_results], ensure_ascii=False))


if __name__ == "__main__":
    main()
