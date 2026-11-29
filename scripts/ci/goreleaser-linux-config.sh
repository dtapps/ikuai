#!/bin/sh
# GoReleaser OSS 不能按 GOOS 过滤 release，这里从完整配置派生 Linux-only 配置。
set -eu

if [ "$#" -ne 1 ]; then
  printf '用法：%s <输出配置路径>\n' "$0" >&2
  exit 2
fi

awk '
  BEGIN { in_builds = 0; skipping = 0; replaced = 0; arch_seen = 0 }
  /^builds:$/ { in_builds = 1; print; next }
  in_builds && /^[^[:space:]#]/ { in_builds = 0 }
  in_builds && /^    goos:$/ {
    print "    goos:"
    print "      - linux"
    skipping = 1
    replaced++
    next
  }
  skipping && /^    goarch:$/ { skipping = 0; arch_seen++ }
  skipping { next }
  { print }
  END {
    if (replaced != 3 || arch_seen != 3) {
      print "expected 3 goos/goarch build matrices, found goos=" replaced ", goarch=" arch_seen > "/dev/stderr"
      exit 1
    }
  }
' .goreleaser.yaml >"$1"
