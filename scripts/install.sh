#!/bin/sh
# ikuai 裸机安装脚本：下载 Release 产物（或使用本地二进制）→ SHA256 校验 →
# 安装到安装目录并注册 systemd 服务（开机自启）。
# 适用于从 Release 下载 tar.gz 归档的部署方式；deb / rpm / pkg.tar.zst 用户走包管理器，不要用本脚本。
#
# 用法：
#   远程一行执行（无需克隆仓库）：
#     curl -fsSL https://cnb.cool/dtapp/ikuai/-/git/raw/master/scripts/install.sh | sudo sh
#   本地执行：
#   sudo sh scripts/install.sh                # 下载最新正式版并安装
#   sudo sh scripts/install.sh v1.2.3         # 安装指定 tag（预发布如 v1.2.3-rc.1 需显式传 tag）
#   sudo sh scripts/install.sh ./ikuai-linux-amd64   # 直接安装本地二进制（不联网）
#
# 下载源自动选择：系统语言（LANG/LC_*）或时区（TZ / /etc/localtime）属于中文 / 东八区
# → CNB（主仓库，国内更快）；否则 → GitHub。可用 IKUAI_SOURCE=cnb|github 强制指定。
#   CNB    ：API https://api.cnb.cool（仓库默认 dtapp/ikuai，需 CNB_TOKEN，权限 repo-release:r）
#   GitHub ：https://api.github.com（仓库默认 dtapps/ikuai，匿名可用）
# 可用环境变量：
#   IKUAI_INSTALL_DIR   安装目录（默认 /opt/ikuai，data/ logs/ temp/ 也在这里生成）
#   SERVER_ADDR         监听地址（默认 0.0.0.0:8080，写入 unit 的 Environment）
#   IKUAI_SOURCE        下载源：cnb / github / auto（默认 auto，按语言时区探测）
#   CNB_REPO            CNB 仓库（默认 dtapp/ikuai）
#   IKUAI_REPO          GitHub 仓库（默认 dtapps/ikuai）
#   CNB_TOKEN           CNB 访问令牌（repo-release:r；仓库私有时必填）
#   IKUAI_DOWNLOAD_URL  直接指定 tar.gz 下载地址（设置后跳过版本解析与选源）
set -eu

DEST_DIR=${IKUAI_INSTALL_DIR:-/opt/ikuai}
SERVER_ADDR=${SERVER_ADDR:-0.0.0.0:8080}
CNB_REPO=${CNB_REPO:-dtapp/ikuai}
GH_REPO=${IKUAI_REPO:-dtapps/ikuai}
SERVICE_NAME=ikuai
UNIT_FILE=/etc/systemd/system/${SERVICE_NAME}.service

# 需要写安装目录与 /etc/systemd，必须是 root
[ "$(id -u)" = "0" ] || {
  echo "请用 root 执行：sudo sh scripts/install.sh" >&2
  exit 1
}

# uname -m → goarch：x86_64→amd64，aarch64/arm64→arm64
map_arch() {
  case "$(uname -m)" in
    x86_64) printf 'amd64' ;;
    aarch64 | arm64) printf 'arm64' ;;
    *) printf '' ;;
  esac
}
ARCH=$(map_arch)
[ -n "$ARCH" ] || {
  echo "不支持的架构：$(uname -m)（仅支持 amd64 / arm64）" >&2
  exit 1
}

# 下载源探测：语言（zh）或时区（东八区）命中其一即走 CNB
detect_source() {
  case "${IKUAI_SOURCE:-auto}" in
    cnb | github) printf '%s\n' "${IKUAI_SOURCE}" && return 0 ;;
  esac
  for v in ${LC_ALL:-} ${LC_CTYPE:-} ${LANG:-}; do
    case "$v" in
      zh* | *_CN* | *CN-* | *.CN*) printf 'cnb' && return 0 ;;
    esac
  done
  case "${TZ:-}" in
    Asia/Shanghai | Asia/Chongqing | Asia/Harbin | Asia/Urumqi | PRC | UTC+8 | GMT+8) printf 'cnb' && return 0 ;;
  esac
  if [ -z "${TZ:-}" ] && [ -L /etc/localtime ]; then
    case "$(readlink /etc/localtime)" in
      *Asia/Shanghai* | *PRC* | *GMT+8* | *UTC+8*) printf 'cnb' && return 0 ;;
    esac
  fi
  printf 'github'
}

# 统一下载函数：优先 curl，退到 wget；第 3 个参数为可选的 Authorization 头
fetch() {
  if command -v curl >/dev/null 2>&1; then
    if [ -n "${3:-}" ]; then
      curl -fsSL --connect-timeout 10 --retry 3 -H "$3" "$1" -o "$2"
    else
      curl -fsSL --connect-timeout 10 --retry 3 "$1" -o "$2"
    fi
  elif command -v wget >/dev/null 2>&1; then
    if [ -n "${3:-}" ]; then
      wget -q -T 30 --header "$3" "$1" -O "$2"
    else
      wget -q -T 30 "$1" -O "$2"
    fi
  else
    echo "需要 curl 或 wget 才能下载" >&2
    exit 1
  fi
}

# 从 release JSON 里解析 tag_name（CNB / GitHub 的字段同名）
parse_tag() {
  sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$1" | head -n 1
}

TMP_DIR=$(mktemp -d /tmp/ikuai-install.XXXXXX)
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM

# ── 第一步：定位 tar.gz ────────────────────────────────────────────────
# 产物命名由发布规范决定：iKuai-<RawVersion>-linux-<arch>.tar.gz（RawVersion = tag 去掉 v 前缀）
ARG=${1:-}
AUTH_HEADER=""
if [ -n "${LOCAL_BIN:-}" ]; then
  :
elif [ -n "$ARG" ] && [ -f "$ARG" ]; then
  # 本地二进制模式：跳过下载与校验
  LOCAL_BIN=$ARG
elif [ -n "${IKUAI_DOWNLOAD_URL:-}" ]; then
  TARBALL=$TMP_DIR/custom.tar.gz
  echo "[安装] 下载 $IKUAI_DOWNLOAD_URL"
  fetch "$IKUAI_DOWNLOAD_URL" "$TARBALL"
else
  SOURCE=$(detect_source)
  if [ "$SOURCE" = "cnb" ]; then
    [ -n "${CNB_TOKEN:-}" ] || {
      echo "CNB 源需要访问令牌：export CNB_TOKEN=<token>（docs.cnb.cool/zh/guide/access-token.html，权限 repo-release:r）" >&2
      exit 1
    }
    AUTH_HEADER="Authorization: Bearer ${CNB_TOKEN}"
    API_BASE="https://api.cnb.cool/${CNB_REPO}"
    echo "[安装] 下载源：CNB（${CNB_REPO}）"
  else
    API_BASE="https://api.github.com/repos/${GH_REPO}"
    echo "[安装] 下载源：GitHub（${GH_REPO}）"
  fi

  if [ -n "$ARG" ]; then
    # 版本入参统一成 v 前缀的 tag 形态
    case "$ARG" in
      [vV]*) TAG=$ARG ;;
      *) TAG="v$ARG" ;;
    esac
  else
    echo "[安装] 查询最新正式版…"
    fetch "$API_BASE/releases/latest" "$TMP_DIR/release.json" "$AUTH_HEADER"
    TAG=$(parse_tag "$TMP_DIR/release.json")
    [ -n "$TAG" ] || {
      echo "无法解析最新版本（预发布不会标记 latest），可显式传入 tag：sudo sh scripts/install.sh v1.2.3-rc.1" >&2
      exit 1
    }
  fi

  RAW=$(printf '%s' "$TAG" | sed -E 's/^[vV]//')
  FILENAME="iKuai-${RAW}-linux-${ARCH}.tar.gz"
  TARBALL="$TMP_DIR/$FILENAME"

  echo "[安装] 下载 $FILENAME（$TAG）"
  if [ "$SOURCE" = "cnb" ]; then
    # CNB：下载接口 302 到时效地址（12h），curl/wget -L 跟随
    fetch "$API_BASE/releases/download/${TAG}/${FILENAME}" "$TARBALL" "$AUTH_HEADER"
    fetch "$API_BASE/releases/download/${TAG}/SHA256SUMS" "$TMP_DIR/SHA256SUMS" "$AUTH_HEADER" \
      || echo "[安装] ⚠ 下载 SHA256SUMS 失败，跳过校验" >&2
  else
    fetch "https://github.com/${GH_REPO}/releases/download/${TAG}/${FILENAME}" "$TARBALL"
    fetch "https://github.com/${GH_REPO}/releases/download/${TAG}/SHA256SUMS" "$TMP_DIR/SHA256SUMS" \
      || echo "[安装] ⚠ 下载 SHA256SUMS 失败，跳过校验" >&2
  fi
fi

# ── 第二步：SHA256 校验（规范要求 Release 附带 SHA256SUMS 覆盖全部产物）────
if [ -z "${LOCAL_BIN:-}" ] && [ -f "$TMP_DIR/SHA256SUMS" ]; then
  line=$(awk -v f="$(basename "$TARBALL")" '$2 == f {print; exit}' "$TMP_DIR/SHA256SUMS")
  if [ -n "$line" ]; then
    printf '%s\n' "$line" >"$TMP_DIR/check.txt"
    if command -v sha256sum >/dev/null 2>&1; then
      (cd "$TMP_DIR" && sha256sum -c check.txt)
    elif command -v shasum >/dev/null 2>&1; then
      (cd "$TMP_DIR" && shasum -a 256 -c check.txt)
    else
      echo "[安装] ⚠ 本机没有 sha256 工具，跳过校验" >&2
    fi
  else
    echo "[安装] ⚠ SHA256SUMS 中没有 $(basename "$TARBALL")，跳过校验" >&2
  fi
fi

# ── 第三步：从归档取出二进制 ───────────────────────────────────────────
if [ -z "${LOCAL_BIN:-}" ]; then
  tar -xzf "$TARBALL" -C "$TMP_DIR"
  LOCAL_BIN="$TMP_DIR/ikuai-linux-${ARCH}"
  # 兜底：归档内只应有 ikuai-linux-<arch>，找不到就全目录找一次
  [ -f "$LOCAL_BIN" ] || LOCAL_BIN=$(find "$TMP_DIR" -type f -name 'ikuai-linux-*' -print -quit)
  [ -n "$LOCAL_BIN" ] && [ -f "$LOCAL_BIN" ] || {
    echo "归档内没有找到 ikuai-linux-* 二进制" >&2
    exit 1
  }
fi

# ── 第四步：安装到安装目录并注册 systemd 服务 ─────────────────────────
install -d -m 0755 "$DEST_DIR"
install -d -m 0750 "$DEST_DIR/data" "$DEST_DIR/logs" "$DEST_DIR/temp"
install -m 0755 "$LOCAL_BIN" "${DEST_DIR}/${SERVICE_NAME}"

cat >"$UNIT_FILE" <<EOF
[Unit]
Description=iKuai Monitor Panel
After=network-online.target

[Service]
WorkingDirectory=${DEST_DIR}
ExecStart=${DEST_DIR}/${SERVICE_NAME}
Environment=SERVER_ADDR=${SERVER_ADDR}
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload
  systemctl enable --now "$SERVICE_NAME"
  echo "✓ 已安装并启动：systemctl status ${SERVICE_NAME}"
else
  echo "✓ 已安装到 ${DEST_DIR}（未检测到 systemd，手动启动：cd ${DEST_DIR} && SERVER_ADDR=${SERVER_ADDR} ./${SERVICE_NAME}）"
fi

echo "面板地址：http://<主机IP>:${SERVER_ADDR#0.0.0.0:}（首次启动后先访问 /account 添加连接信息）"
