@echo off
title LUMORA dev env
REM ============================================================
REM  LUMORA 商城 - 一键启动开发环境 (Windows)
REM  前置：MySQL 已启动，且已执行过 product-api/product.sql 与 seed.sql 建库灌种
REM  依赖：Go、Node 已在 PATH；首次需 cd web && npm install
REM  注意：本文件必须保存为 ANSI(GBK) 编码 + CRLF 换行，不要加 chcp，否则会乱码/解析错位
REM ============================================================
cd /d %~dp0

echo ============================================
echo   LUMORA dev env
echo   user-api    :8888  (go run)
echo   product-api :8889  (go run)
echo   web(Vite)   :5173  (npm run dev)
echo   打开 http://localhost:5173
echo   后台入口: 先登录 admin@example.com / Admin123 ，再访问 /admin
echo ============================================

start "user-api" cmd /k "cd /d %~dp0user-api && go run ."
start "product-api" cmd /k "cd /d %~dp0product-api && go run ."
start "web" cmd /k "cd /d %~dp0web && npm run dev"

echo 已在三个新窗口启动服务，请等待 Go 编译与 Vite 启动完成。
echo 关闭方法：直接关闭三个服务窗口即可。
pause
