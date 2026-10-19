#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""端到端测试 product-api 与 user-api 的公开接口 + 管理端鉴权链路。"""
import json
import urllib.request
import urllib.error

PB = "http://127.0.0.1:8889"
UB = "http://127.0.0.1:8888"
ADMIN_EMAIL = "admin@example.com"
ADMIN_PASSWORD = "Admin123"

opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def call(method, url, data=None, token=None, as_json=True):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    body = json.dumps(data).encode("utf-8") if data is not None else None
    req = urllib.request.Request(url, data=body, method=method, headers=headers)
    try:
        with opener.open(req, timeout=10) as resp:
            raw = resp.read().decode("utf-8")
            return resp.status, (json.loads(raw) if as_json and raw else raw)
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "ignore")
        return e.code, raw
    except Exception as e:  # noqa
        return -1, repr(e)


def show(label, status, body):
    s = body if isinstance(body, str) else json.dumps(body, ensure_ascii=False)
    print(f"[{label}] HTTP {status} | {s[:300]}")


print("=== 公开接口 ===")
show("home", *call("GET", PB + "/api/home"))
show("categories", *call("GET", PB + "/api/categories"))
show("products?cat=1", *call("GET", PB + "/api/products?categoryId=1"))
show("product/1", *call("GET", PB + "/api/products/1"))
show("search=mug", *call("GET", PB + "/api/products?keyword=mug"))

print("\n=== 管理端鉴权 ===")
show("admin no token (expect 401)", *call("POST", PB + "/api/admin/categories",
      {"name": "X", "slug": "x"}))

# 注册管理员（已存在则忽略）
r = call("POST", UB + "/api/users/register",
         {"email": ADMIN_EMAIL, "password": ADMIN_PASSWORD, "name": "Admin"})
print("register admin:", r[0])

# 登录
status, body = call("POST", UB + "/api/users/login",
                    {"email": ADMIN_EMAIL, "password": ADMIN_PASSWORD})
if status == 200 and isinstance(body, dict) and "token" in body:
    token = body["token"]
    print("login OK, token len =", len(token))
    show("admin WITH token (expect 200)", *call("POST", PB + "/api/admin/categories",
          {"name": "TestCat", "slug": "testcat", "image": "/uploads/products/hero.png", "sort": 99}, token=token))
else:
    print("login FAILED:", status, body)
