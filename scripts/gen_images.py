#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
用 SenseNova U1.5 Lite 生成外贸商城商品图，并下载到 web/public/uploads/products/。

Token 从用户级 MEMORY.md 中按正则抽取（避免明文硬编码）。
用法:
  python scripts/gen_images.py            # 生成全部
  python scripts/gen_images.py --only prod_mug   # 仅重生成某张
"""
import os
import re
import sys
import json
import urllib.request
import urllib.error

MEMORY_PATH = os.path.expanduser(
    r"~\AppData\Roaming\..\workbuddy\user-87490430-3648-4c60-952a-cc8100c8e7cf-personal\MEMORY.md"
)
# 上面的路径在 Windows 上等价展开可能不准，做兜底
if not os.path.exists(MEMORY_PATH):
    MEMORY_PATH = r"C:/Users/lishu/.workbuddy/user-87490430-3648-4c60-952a-cc8100c8e7cf-personal/MEMORY.md"

API = "https://token.sensenova.cn/v1/images/generations"

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT_DIR = os.path.join(ROOT, "web", "public", "uploads", "products")


def load_token() -> str:
    with open(MEMORY_PATH, "r", encoding="utf-8") as f:
        text = f.read()
    m = re.search(r"sk-[A-Za-z0-9]+", text)
    if not m:
        raise RuntimeError("未在 MEMORY.md 中找到 SenseNova token (sk-...)")
    return m.group(0).strip()


def generate(token: str, prompt: str, size: str):
    body = json.dumps(
        {
            "model": "sensenova-u1.5-lite",
            "prompt": prompt,
            "n": 1,
            "size": size,
            "output_format": "png",
            "response_format": "url",
            "watermark": False,
        }
    ).encode("utf-8")
    req = urllib.request.Request(API, data=body, method="POST")
    req.add_header("Authorization", "Bearer " + token)
    req.add_header("Content-Type", "application/json")
    with urllib.request.urlopen(req, timeout=180) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    return data["data"][0]["url"]


def download(url: str, path: str):
    req = urllib.request.Request(url)
    with urllib.request.urlopen(req, timeout=180) as resp:
        img = resp.read()
    with open(path, "wb") as f:
        f.write(img)


# (key, 英文 prompt, size)
JOBS = [
    ("hero",
     "Modern global e-commerce and cross-border trade concept, stacked cardboard parcel packages and a cargo container with a subtle world map backdrop, bright clean studio lighting, blue and orange accent colors, professional commercial banner composition, no text, no logo",
     "2720x1536"),

    ("cat_home",
     "Cozy modern home and kitchen flatlay, wooden table with ceramic tableware, a coffee mug, cutlery and green plants, bright natural light, commercial product photography, no text",
     "1536x1536"),
    ("cat_electronics",
     "Minimalist flatlay of modern consumer electronics gadgets, wireless earbuds, a smartwatch and a wireless charger, on a clean white background, studio lighting, no text",
     "1536x1536"),
    ("cat_fashion",
     "Fashion flatlay, a canvas tote bag, a knit beanie hat, sunglasses and a scarf, beige and earth tones, clean white background, studio product photography, no text",
     "1536x1536"),
    ("cat_outdoor",
     "Outdoor and sports gear flatlay, an insulated water bottle, a camping lantern and a backpack, on natural wood background, adventure theme, bright light, no text",
     "1536x1536"),
    ("cat_beauty",
     "Beauty and personal care flatlay, a jade facial roller, skincare bottles and fresh flowers, soft pink tones, clean background, studio photography, no text",
     "1536x1536"),
    ("cat_toys",
     "Wooden toys and gifts flatlay, a brain teaser puzzle and building blocks, on a pastel background, child friendly, bright light, no text",
     "1536x1536"),

    ("prod_mug",
     "A set of two ceramic coffee mugs in matte pastel colors, on a white background, professional product photography, soft shadow, no text",
     "1536x1536"),
    ("prod_candle",
     "A glass jar scented soy candle with a wooden lid, warm ambient glow, on a white background, minimal product photography, no text",
     "1536x1536"),
    ("prod_earbuds",
     "Wireless bluetooth earbuds in an open charging case, white, on a white background, clean product photography, studio lighting, no text",
     "1536x1536"),
    ("prod_watch",
     "A modern smart fitness watch with a black silicone band, on a white background, product photography, no text",
     "1536x1536"),
    ("prod_tote",
     "A beige canvas tote shopping bag, minimalist design, on a white background, product photography, soft light, no text",
     "1536x1536"),
    ("prod_bottle",
     "An insulated stainless steel water bottle in matte blue, on a white background, product photography, no text",
     "1536x1536"),
    ("prod_roller",
     "A jade facial roller and a gua sha stone, on a soft pink background, beauty product photography, soft light, no text",
     "1536x1536"),
    ("prod_puzzle",
     "A wooden brain teaser puzzle toy, natural wood grain, on a white background, product photography, no text",
     "1536x1536"),
]


def main():
    only = None
    if "--only" in sys.argv:
        only = sys.argv[sys.argv.index("--only") + 1]
    token = load_token()
    print("token loaded, length =", len(token))
    os.makedirs(OUT_DIR, exist_ok=True)
    manifest = {}
    # 已有 manifest 先读入，便于增量
    mpath = os.path.join(OUT_DIR, "manifest.json")
    if os.path.exists(mpath):
        try:
            manifest = json.load(open(mpath, "r", encoding="utf-8"))
        except Exception:
            manifest = {}
    for key, prompt, size in JOBS:
        if only and key != only:
            continue
        try:
            url = generate(token, prompt, size)
            path = os.path.join(OUT_DIR, key + ".png")
            download(url, path)
            manifest[key] = key + ".png"
            print("OK   %-14s -> %s (%d bytes)" % (key, path, os.path.getsize(path)))
        except Exception as e:
            print("FAIL %-14s %r" % (key, e))
    with open(mpath, "w", encoding="utf-8") as f:
        json.dump(manifest, f, indent=2, ensure_ascii=False)
    print("DONE. manifest:", json.dumps(manifest, ensure_ascii=False))


if __name__ == "__main__":
    main()
