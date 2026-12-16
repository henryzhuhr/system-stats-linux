#!/bin/sh
# 共享隔离的回环网络，不挂载宿主机目录，不开放端口。
set -eu
cd "$(dirname "$0")/.."
version=$(cat VERSION)
api=${STATS_IMAGE:-system-stats-linux:v$version}
web=${STATS_WEB_IMAGE:-system-stats-web:v$version}
tmp=$(mktemp -d)
cleanup() {
    if [ -n "${backend:-}" ]; then docker rm -f "$backend" >/dev/null; fi
    if [ -n "${frontend:-}" ]; then docker rm -f "$frontend" >/dev/null; fi
    rm -rf "$tmp"
}
trap cleanup EXIT
frontend=$(docker run -d --network none "$web")
request() {
    docker exec "$frontend" wget -q -T 3 -O - "http://127.0.0.1:8080/$1"
}
wait_for() {
    for attempt in 1 2 3 4 5; do
        if request "$1" | grep -q "$2"; then return 0; fi
        sleep 1
    done
    echo "请求验证失败 $1" >&2
    return 1
}
wait_for stats/cpu/ 'id="app"'
docker exec "$frontend" sh -c 'wget -S -O /dev/null http://127.0.0.1:8080/healthz 2>&1 | grep "502 Bad Gateway"'
backend=$(docker run -d --network "container:$frontend" "$api" -modules=cpu,memory)
wait_for healthz '"ready":true'
docker logs "$backend" 2>&1 | grep -Fq "\"version\":\"$version\""
docker exec "$frontend" sh -c 'grep -Fq "$1" /usr/share/nginx/html/assets/*.js' sh "$version"
wait_for api/v1/stats '"memory_status":"ok"'
wait_for 'api/v1/history?module=cpu' '"sampled_at"'
for id in "$frontend" "$backend"; do
    for file in VERSION LICENSE; do
        docker cp "$id:/$file" "$tmp/$file"
        cmp "$file" "$tmp/$file"
    done
done
echo '前后端联调通过'
