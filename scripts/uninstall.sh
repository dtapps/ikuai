#!/bin/sh
# ikuai 裸机卸载脚本：停止并移除 systemd 服务与二进制。
# 默认保留安装目录下的 data/ logs/ temp/（避免误删采集数据）；加 --purge 一并删除整个安装目录。
#
# 用法：
#   sudo sh scripts/uninstall.sh [--purge]
#   环境变量 IKUAI_INSTALL_DIR 与 install.sh 对应（默认 /opt/ikuai）。
set -eu

DEST_DIR=${IKUAI_INSTALL_DIR:-/opt/ikuai}
SERVICE_NAME=ikuai
UNIT_FILE=/etc/systemd/system/${SERVICE_NAME}.service
PURGE=0
for arg in "$@"; do
  case "$arg" in
    --purge) PURGE=1 ;;
    *)
      echo "未知参数：$arg（用法：sudo sh scripts/uninstall.sh [--purge]）" >&2
      exit 2
      ;;
  esac
done

[ "$(id -u)" = "0" ] || {
  echo "请用 root 执行：sudo sh scripts/uninstall.sh" >&2
  exit 1
}

# 停止并禁用服务，移除 unit 文件
if command -v systemctl >/dev/null 2>&1; then
  systemctl disable --now "$SERVICE_NAME" >/dev/null 2>&1 || true
  rm -f "$UNIT_FILE"
  systemctl daemon-reload >/dev/null 2>&1 || true
fi

# 移除二进制；数据目录默认保留，只有 --purge 才删除整个安装目录
rm -f "${DEST_DIR}/${SERVICE_NAME}"
if [ "$PURGE" = "1" ]; then
  rm -rf "$DEST_DIR"
  echo "✓ 已卸载并删除安装目录 ${DEST_DIR}"
else
  echo "✓ 已卸载（保留数据目录 ${DEST_DIR}，含 data/ logs/ temp/；确认不要可手动删除，或重跑加 --purge）"
fi
