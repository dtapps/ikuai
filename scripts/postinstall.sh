#!/bin/sh
set -eu

# 运行时数据由 internal/helper/sys_env 默认写到 data/；系统包安装后统一放入 /var/lib/ikuai。
install -d -m 0750 /var/lib/ikuai
exit 0
