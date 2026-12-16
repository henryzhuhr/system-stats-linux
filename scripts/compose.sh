#!/bin/sh
# 在仓库根目录共用同一组版本化镜像，也可通过环境变量覆盖。
set -eu
cd "$(dirname "$0")/.."
version=$(cat VERSION)
export STATS_IMAGE="${STATS_IMAGE:-system-stats-linux:v$version}"
export STATS_WEB_IMAGE="${STATS_WEB_IMAGE:-system-stats-web:v$version}"
if [ "${1:-}" = build ]; then
    docker build -t "$STATS_IMAGE" .
    docker build -f front/Dockerfile -t "$STATS_WEB_IMAGE" .
    exit 0
fi
exec docker compose -f compose.yaml -f front/compose.yaml "$@"
