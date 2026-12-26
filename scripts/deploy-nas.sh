#!/usr/bin/env bash
# 适用于飞牛OS、群晖 DSM（Container Manager）等支持 Docker Compose 的 NAS 环境。
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  cp .env.example .env
  echo "已生成 .env，请按需修改其中的密码与 JWT 密钥后重新执行。"
fi
mkdir -p data/media scrapers

if docker compose version >/dev/null 2>&1; then
  docker compose up -d --build
else
  docker-compose up -d --build
fi

echo "Atana 已启动，默认访问 http://<NAS 地址>:${ATANA_PORT:-8888}"
