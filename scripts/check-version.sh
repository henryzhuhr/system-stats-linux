#!/bin/sh
set -eu

# 项目允许正式版本和从 1 开始编号的候选版本。
version=$(cat VERSION)
number='(0|[1-9][0-9]*)'
if [ "$(awk 'END {print NR}' VERSION)" != 1 ] ||
   ! printf '%s\n' "$version" | grep -Eq "^$number[.]$number[.]$number(-rc[.][1-9][0-9]*)?$"; then
    echo "VERSION 格式错误" >&2
    exit 1
fi
case "${1:-}" in
    chore/release-*|refs/tags/*)
        case "$1" in
            "chore/release-v$version"|"refs/tags/v$version") ;;
            *) echo "发布分支或标签与 VERSION 不一致" >&2; exit 1 ;;
        esac ;;
esac

# npm ci 不会强制包版本与项目版本相同，显式校验两处锁文件字段。
node - "$version" <<'JS'
const manifest = require("./front/package.json");
const lock = require("./front/package-lock.json");
const versions = [manifest.version, lock.version, lock.packages[""].version];
if (versions.some(value => value !== process.argv[2])) {
  console.error("前端包版本与 VERSION 不一致");
  process.exit(1);
}
JS
