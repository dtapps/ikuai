#!/bin/sh
#
# 生成 Release 正文（Markdown）。
#
# 事实来源：CNB 的 .cnb/workflows/release.yml 与 GitHub 的 .github/workflows/release.yml
# 都调用这一份，避免两边各写一遍表格/标题/下载链接，改一处忘一处。
#
# 只用环境变量传参（不解析位置参数），这样两条流水线都能直接 `sh scripts/ci/render-release-body.sh`：
#
#   VERSION       必填，归一化后的版本号（带 v 前缀），如 v1.2.3-rc.1
#   PRERELEASE    必填，true / false，决定是否加「预发布」警示块
#   DL_BASE       必填，附件下载基址，如 https://github.com/o/r/releases/download/v1.2.3
#   STABLE_URL    选填，正式版列表页 URL，预发布时提示用户去哪找稳定版
#   ARTIFACT_DIR  选填，产物目录，默认 bin
#   OUT_FILE      选填，输出文件，默认 release_body.md
#   CHANGELOG     选填，更新内容（可多行）；为空时输出「详见提交记录」
#   COMMIT_SHA    选填，提交 SHA；有则加一行提交链接
#   REPO_URL      选填，仓库地址，与 COMMIT_SHA 一起用于拼提交链接
#   BUILD_TIME    选填，构建时间，默认取当前 UTC 时间
#
# 自检（改了格式先跑它）：
#   sh scripts/ci/render-release-body.sh --self-test
#
# ⚠️ 必须保持 POSIX sh 语法：CNB 的 stage 默认用 sh（dash/ash）执行。

set -eu

# 产物名解析：ikuai-{os}-{arch}.tar.gz / ikuai-{os}-{arch}.exe.zip
# 输出三个全局变量 PLAT / ARCH / DESC
parse_artifact_name() {
  fname="$1"
  PLAT='其它'
  ARCH='-'
  DESC='其它'

  # 去掉后缀，拿到 ikuai-linux-amd64 / ikuai-windows-amd64.exe 这种主干
  case "${fname}" in
    *.tar.gz) stem="${fname%.tar.gz}" ;;
    *.zip) stem="${fname%.zip}" ;;
    *) return 0 ;;
  esac
  case "${stem}" in
    *.exe) stem="${stem%.exe}" ;;
  esac

  # 主干按 - 切成三段：名字-os-arch
  rest="${stem#*-}"
  os="${rest%%-*}"
  arch="${rest#*-}"

  case "${os}" in
    linux) PLAT='Linux' ;;
    windows) PLAT='Windows' ;;
    darwin) PLAT='macOS' ;;
    *) PLAT="${os}" ;;
  esac

  case "${arch}" in
    amd64) ARCH='x86_64' ;;
    arm64) ARCH='ARM64' ;;
    *) ARCH="${arch}" ;;
  esac

  case "${fname}" in
    *.zip) DESC='压缩包 (zip)' ;;
    *.tar.gz) DESC='压缩包 (tar.gz)' ;;
  esac
}

render_body() {
  : "${VERSION:?VERSION 为空}"
  : "${PRERELEASE:?PRERELEASE 为空}"
  : "${DL_BASE:?DL_BASE 为空}"

  artifact_dir="${ARTIFACT_DIR:-bin}"
  out_file="${OUT_FILE:-release_body.md}"

  if [ ! -d "${artifact_dir}" ]; then
    printf '❌ 产物目录不存在: %s\n' "${artifact_dir}" >&2
    return 1
  fi

  if [ "${PRERELEASE}" = 'true' ]; then
    release_type='🚧 预发布版本 (Pre-release)'
  else
    release_type='✅ 正式发布版本 (Stable)'
  fi
  build_time="${BUILD_TIME:-$(date -u '+%Y-%m-%d %H:%M:%S UTC')}"

  # 统计可发布的附件：排除 SHA256SUMS 本身，避免表格里出现一行校验文件
  artifact_count=0
  for f in "${artifact_dir}"/*; do
    [ -e "${f}" ] || continue
    [ -d "${f}" ] && continue
    [ "$(basename "${f}")" = 'SHA256SUMS' ] && continue
    artifact_count=$((artifact_count + 1))
  done

  {
    # 预发布在最前面单独警示：正文往下滚才发现是 rc，人已经点了下载
    if [ "${PRERELEASE}" = 'true' ]; then
      echo '## ⚠️ 预发布版本'
      echo ''
      echo '> 这是预发布版本，可能包含未充分测试的功能，不建议用于生产环境。'
      if [ -n "${STABLE_URL:-}" ]; then
        printf '> 如需稳定版本，请使用 [最新正式版](%s)。\n' "${STABLE_URL}"
      fi
      echo ''
    fi

    echo '## 发布信息'
    echo ''
    echo '| 项目 | 内容 |'
    echo '| --- | --- |'
    printf '| 版本号 | %s |\n' "${VERSION}"
    printf '| 发布类型 | %s |\n' "${release_type}"
    printf '| 是否预发布 | %s |\n' "${PRERELEASE}"
    if [ -n "${COMMIT_SHA:-}" ] && [ -n "${REPO_URL:-}" ]; then
      printf '| 提交 | [%s](%s/commit/%s) |\n' "${COMMIT_SHA}" "${REPO_URL}" "${COMMIT_SHA}"
    fi
    printf '| 构建时间 | %s |\n' "${build_time}"
    echo ''

    echo '## 下载'
    echo ''
    if [ "${artifact_count}" -eq 0 ]; then
      echo '> 本次未产出可下载的附件。'
    else
      echo '| 平台 | 架构 | 文件 | 大小 | 说明 |'
      echo '| --- | --- | --- | --- | --- |'
      for f in "${artifact_dir}"/*; do
        [ -e "${f}" ] || continue
        [ -d "${f}" ] && continue
        fname="$(basename "${f}")"
        [ "${fname}" = 'SHA256SUMS' ] && continue
        # 用 wc -c 取字节数再换算，避免 ls 在非 ASCII 文件名下的解析问题（SC2012）
        fbytes="$(wc -c <"${f}" | tr -d ' ')"
        if [ "${fbytes}" -ge 1048576 ]; then
          fsize="$((fbytes / 1048576))M"
        elif [ "${fbytes}" -ge 1024 ]; then
          fsize="$((fbytes / 1024))K"
        else
          fsize="${fbytes}B"
        fi
        parse_artifact_name "${fname}"
        printf '| %s | %s | [%s](%s/%s) | %s | %s |\n' \
          "${PLAT}" "${ARCH}" "${fname}" "${DL_BASE}" "${fname}" "${fsize}" "${DESC}"
      done
    fi
    echo ''

    # 有 SHA256SUMS 才写校验说明，避免正文承诺一个不存在的文件
    if [ -f "${artifact_dir}/SHA256SUMS" ]; then
      echo '## 校验'
      echo ''
      # shellcheck disable=SC2016 # 反引号是 Markdown 代码标记，不是命令替换
      echo '附件含 `SHA256SUMS`。Linux 用 `sha256sum -c SHA256SUMS`，macOS 用 `shasum -a 256 -c SHA256SUMS`。'
      echo ''
    fi

    echo '## 更新内容'
    echo ''
    if [ -n "${CHANGELOG:-}" ]; then
      printf '%s\n' "${CHANGELOG}"
    else
      echo '详见提交记录。'
    fi
  } >"${out_file}"

  cat "${out_file}"
}

# 直接执行才渲染/自检；被 source 时只导出函数。
# 判定用 $0 的 basename（不能用 BASH_SOURCE，dash 会 Bad substitution）。
if [ "${0##*/}" != 'render-release-body.sh' ] && [ "${1:-}" != '--self-test' ]; then
  # shellcheck disable=SC2317
  return 0 2>/dev/null || exit 0
fi

if [ "${1:-}" = '--self-test' ]; then
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "${tmp_dir}"' EXIT

  mkdir -p "${tmp_dir}/bin"
  : >"${tmp_dir}/bin/ikuai-linux-amd64.tar.gz"
  : >"${tmp_dir}/bin/ikuai-linux-arm64.tar.gz"
  : >"${tmp_dir}/bin/ikuai-windows-amd64.exe.zip"
  : >"${tmp_dir}/bin/ikuai-darwin-arm64.tar.gz"
  : >"${tmp_dir}/bin/SHA256SUMS"

  failures=0
  expect() {
    # expect <文件> <期望出现的行> <说明>
    if grep -qF -- "$2" "$1"; then
      printf '  ✓ %s\n' "$3"
    else
      printf '  ✗ %s（未找到: %s）\n' "$3" "$2"
      failures=$((failures + 1))
    fi
  }
  reject() {
    if grep -qF -- "$2" "$1"; then
      printf '  ✗ %s（不应出现: %s）\n' "$3" "$2"
      failures=$((failures + 1))
    else
      printf '  ✓ %s\n' "$3"
    fi
  }

  echo '── 正式版 ──'
  VERSION='v1.2.3' PRERELEASE='false' DL_BASE='https://example.com/dl/v1.2.3' \
    ARTIFACT_DIR="${tmp_dir}/bin" OUT_FILE="${tmp_dir}/stable.md" CHANGELOG='- 修复 A
- 优化 B' \
    render_body >/dev/null
  expect "${tmp_dir}/stable.md" '| 版本号 | v1.2.3 |' '版本号正确'
  expect "${tmp_dir}/stable.md" '| 是否预发布 | false |' '预发布字段为 false'
  expect "${tmp_dir}/stable.md" '✅ 正式发布版本 (Stable)' '正式版标记'
  expect "${tmp_dir}/stable.md" '| Linux | x86_64 | [ikuai-linux-amd64.tar.gz](https://example.com/dl/v1.2.3/ikuai-linux-amd64.tar.gz) |' 'Linux x86_64 下载行'
  expect "${tmp_dir}/stable.md" '| Windows | x86_64 | [ikuai-windows-amd64.exe.zip]' 'Windows 下载行'
  expect "${tmp_dir}/stable.md" '| macOS | ARM64 | [ikuai-darwin-arm64.tar.gz]' 'macOS 下载行'
  expect "${tmp_dir}/stable.md" '- 修复 A' '更新内容保留'
  expect "${tmp_dir}/stable.md" '## 校验' '有 SHA256SUMS 时写校验节'
  reject "${tmp_dir}/stable.md" '## ⚠️ 预发布版本' '正式版不出现预发布警示'
  reject "${tmp_dir}/stable.md" 'SHA256SUMS |' '校验文件不进下载表格'

  echo '── 预发布 ──'
  VERSION='v1.2.3-rc.1' PRERELEASE='true' DL_BASE='https://example.com/dl/v1.2.3-rc.1' \
    STABLE_URL='https://example.com/releases/latest' \
    ARTIFACT_DIR="${tmp_dir}/bin" OUT_FILE="${tmp_dir}/pre.md" \
    render_body >/dev/null
  expect "${tmp_dir}/pre.md" '## ⚠️ 预发布版本' '预发布警示块'
  expect "${tmp_dir}/pre.md" '| 是否预发布 | true |' '预发布字段为 true'
  expect "${tmp_dir}/pre.md" '🚧 预发布版本 (Pre-release)' '预发布标记'
  expect "${tmp_dir}/pre.md" '[最新正式版](https://example.com/releases/latest)' '稳定版指引链接'
  expect "${tmp_dir}/pre.md" '详见提交记录。' '无 changelog 时的兜底文案'

  echo '── 空产物目录 ──'
  mkdir -p "${tmp_dir}/empty"
  VERSION='v1.2.3' PRERELEASE='false' DL_BASE='https://example.com/dl/v1.2.3' \
    ARTIFACT_DIR="${tmp_dir}/empty" OUT_FILE="${tmp_dir}/empty.md" \
    render_body >/dev/null
  expect "${tmp_dir}/empty.md" '> 本次未产出可下载的附件。' '空目录提示而不是空表格'
  reject "${tmp_dir}/empty.md" '| 平台 | 架构 |' '空目录不画表头'

  if [ "${failures}" -ne 0 ]; then
    printf '\n自检失败: %d 项\n' "${failures}" >&2
    exit 1
  fi
  printf '\n自检通过\n'
  exit 0
fi

render_body
