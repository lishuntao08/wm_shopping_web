import sys, time, threading, json, urllib.parse, http.client
from concurrent.futures import ThreadPoolExecutor

URL = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8889/api/products"
CONC = int(sys.argv[2]) if len(sys.argv) > 2 else 50
DUR = float(sys.argv[3]) if len(sys.argv) > 3 else 10

parsed = urllib.parse.urlparse(URL)
host = parsed.hostname
port = parsed.port or (443 if parsed.scheme == "https" else 80)
path = parsed.path or "/"
if parsed.query:
    path += "?" + parsed.query

lock = threading.Lock()
lat = []
errors = 0
stop = False
start = time.time()


def make_conn():
    # 显式 keep-alive：复用同一 TCP 连接，避免 localhost 端口耗尽
    return http.client.HTTPConnection(host, port, timeout=10)


def worker():
    global errors
    conn = make_conn()
    while not stop:
        t0 = time.perf_counter()
        try:
            conn.request("GET", path, headers={"User-Agent": "loadtest", "Connection": "keep-alive"})
            resp = conn.getresponse()
            resp.read()
            if resp.status != 200:
                with lock:
                    errors += 1
                if resp.status >= 500:
                    conn.close()
                    conn = make_conn()
        except Exception:
            with lock:
                errors += 1
            try:
                conn.close()
            except Exception:
                pass
            conn = make_conn()
            continue
        t1 = time.perf_counter()
        with lock:
            lat.append((t1 - t0) * 1000)


with ThreadPoolExecutor(max_workers=CONC) as ex:
    for _ in range(CONC):
        ex.submit(worker)
    time.sleep(DUR)
    stop = True

elapsed = time.time() - start
lat.sort()
total = len(lat) + errors
rps = len(lat) / elapsed
if lat:
    p50 = lat[len(lat) // 2]
    p95 = lat[int(len(lat) * 0.95)]
    mean = sum(lat) / len(lat)
    mx, mn = lat[-1], lat[0]
else:
    p50 = p95 = mean = mx = mn = 0

print(json.dumps({
    "url": URL,
    "concurrency": CONC,
    "duration_s": round(elapsed, 2),
    "total_requests": total,
    "ok": len(lat),
    "errors": errors,
    "throughput_rps": round(rps, 1),
    "latency_ms": {
        "min": round(mn, 2), "mean": round(mean, 2),
        "p50": round(p50, 2), "p95": round(p95, 2), "max": round(mx, 2),
    },
}, ensure_ascii=False))
