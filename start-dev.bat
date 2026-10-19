@echo off
title LUMORA dev env
REM ============================================================
REM  LUMORA 一键开发环境启动脚本 (Windows)
REM  前置：MySQL 已启动；首次需执行 product-api/product.sql 与 seed.sql 初始化
REM  依赖：Go 与 Node 已在 PATH；已执行 cd web && npm install
REM  说明：优先运行已编译的二进制（启动快、占资源少、压测更准）；
REM        若对应 .exe 不存在则回退到 go run（改代码后请先 go build 一下）。
REM  注意：本文件须保存为 ANSI(GBK) 编码 + CRLF 换行，不要加 chcp，否则中文会乱码。
REM ============================================================
cd /d %~dp0

echo ============================================
echo   LUMORA dev env
echo   user-api    :8888  (binary / go run)
echo   product-api :8889  (binary / go run)
echo   web(Vite)   :5173  (npm run dev)
echo   访问 http://localhost:5173
echo   后台入口: 先登录 admin@example.com / Admin123 ，再访问 /admin
echo   提示: product-api 已启用 Redis 缓存旁路；本机未装 Redis 时自动降级到数据库，不影响运行。
echo ============================================

REM user-api
if exist "user-api\user-api.exe" (
  start "user-api" cmd /k "cd /d %~dp0user-api && user-api.exe -f etc/user-api.yaml"
) else (
  start "user-api" cmd /k "cd /d %~dp0user-api && go run ."
)

REM product-api
if exist "product-api\product-api.exe" (
  start "product-api" cmd /k "cd /d %~dp0product-api && product-api.exe -f etc/product-api.yaml"
) else (
  start "product-api" cmd /k "cd /d %~dp0product-api && go run ."
)

REM web
start "web" cmd /k "cd /d %~dp0web && npm run dev"

echo 三个窗口已启动，请等待 Go 编译 / Vite 启动完成。
echo 关闭环境直接关掉这三个窗口即可。
pause
