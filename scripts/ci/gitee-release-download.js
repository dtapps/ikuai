#!/usr/bin/env node
'use strict';

// 从 CNB（默认）或 GitHub Release 下载产物到 assets/，并写出发布清单 gitee-release.json。
//
// DOWNLOAD_SOURCE=cnb|github（默认 cnb）决定同一次发布只从某一个平台搬附件，绝不混用：
// 包里注入了 RepoSource，客户端据此选升级通道，混源等于随机分配升级通道。
//
// cnb（默认）：
//   - 附件名固定（CNB 的 git:release 上传 bin/*，见 .cnb/workflows/release.yml）；
//   - 下载地址 https://cnb.cool/<repo>/-/releases/download/<tag>/<文件名>；
//   - 大小用 Range: bytes=1- 从 Content-Range 读真实总长 —— 各平台自己编译，同版本
//     字节数不同，绝不能复用 GitHub 的 asset.size；
//   - 正文本地生成；全程不碰 GitHub API（CNB API 匿名 401，也没有可复用的元数据）。
// github：
//   - 清单 / 大小 / 正文取 GitHub Release 元数据，附件用 browser_download_url；
//   - 下载经 daocloud / ghfast.top / gh-proxy.com / 直连 四级回退。
//
// 唯一的跳过规则：**单文件 > 100MB**（Gitee 单附件上限），这类文件在境内链路要传
// 几分钟，只是为了让服务端拒收，所以连下载都不做。
// 其它产物一律照常下载并上传 —— updater-*、BUILD_TIME、GIT_COMMIT、SHA256SUMS、
// 以及某次体积没超 100MB 的 AppImage 都不特殊处理。
//
// 环境变量：
//   DOWNLOAD_SOURCE       cnb（默认）| github
//   RELEASE_VERSION       可选，v1.2.3 / 1.2.3 / nightly；留空取最新 tag
//   PRERELEASE            可选，shell 的 resolve-prerelease.sh 判定后传入 true/false
//   CNB_REPO              CNB 仓库 slug，默认 dtapp/ikuai（不带 s，与 GitHub 不同）
//   CNB_BASE              CNB 站点根，默认 https://cnb.cool（本地联调用）
//   CNB_ASSETS            可选，逗号分隔附件名，覆盖下方固定清单
//   IKUAI_GITHUB_TOKEN    可选，避开 api.github.com 匿名限流
//   OUT_DIR               默认 assets
//   MANIFEST              默认 gitee-release.json
//   MAX_FILE_BYTES        默认 100MB（Gitee 单附件上限）
//   MAX_TOTAL_BYTES       默认 800MB（仓库 1GB 留余量）
//
// --resolve-tag：只打印最新 tag 到 stdout，供 shell 在 VERSION 为空时取版本号。
//   cnb 源从 git tag（本地优先、必要时 ls-remote CNB 仓库）取，不碰任何 Release API；
//   github 源取 GitHub /releases/latest 的 tag_name。

const fs = require('fs');
const http = require('http');
const https = require('https');

const OUT_DIR = process.env.OUT_DIR || 'assets';
const MANIFEST = process.env.MANIFEST || 'gitee-release.json';
const GH_API = process.env.GH_API || 'https://api.github.com/repos/dtapps/ikuai';
const GH_TOKEN = (process.env.IKUAI_GITHUB_TOKEN || '').trim();
const CNB_REPO = (process.env.CNB_REPO || 'dtapp/ikuai').trim();
const CNB_BASE = (process.env.CNB_BASE || 'https://cnb.cool').trim().replace(/\/$/, '');
const MAX_FILE = Number(process.env.MAX_FILE_BYTES || 100 * 1024 * 1024);
const MAX_TOTAL = Number(process.env.MAX_TOTAL_BYTES || 800 * 1024 * 1024);

const rawSource = (process.env.DOWNLOAD_SOURCE || '').trim().toLowerCase();
if (rawSource && rawSource !== 'cnb' && rawSource !== 'github') {
  console.error('错误：DOWNLOAD_SOURCE 只能是 cnb 或 github，收到：' + rawSource);
  process.exit(1);
}
const SOURCE = rawSource || 'cnb'; // 空值按 cnb 处理，与 shell 层归一化口径一致
const PRE_FROM_SHELL = /^(true|1)$/i.test((process.env.PRERELEASE || '').trim());

// CNB Release 上传的是 bin/*，而 bin/ 由 make build-all 产出这 6 个压缩包 + 校验和。
// 固定清单是 cnb 源能「不碰 API」的前提：没有元数据接口可以列附件。
const CNB_ASSETS_DEFAULT = [
  'ikuai-linux-amd64.tar.gz',
  'ikuai-linux-arm64.tar.gz',
  'ikuai-windows-amd64.zip',
  'ikuai-windows-arm64.zip',
  'ikuai-darwin-amd64.tar.gz',
  'ikuai-darwin-arm64.tar.gz',
  'SHA256SUMS'
];
const CNB_ASSETS = (process.env.CNB_ASSETS || '')
  .split(',').map((s) => s.trim()).filter(Boolean);
const CNB_FILES = CNB_ASSETS.length ? CNB_ASSETS : CNB_ASSETS_DEFAULT;

// 境内直连 GitHub 资产只有 10~30 KB/s 且常被掐断，所以先走代理镜像，直连只做兜底。
// cnb 源只有一条直连线：那几个镜像都是 GitHub 代理，套到 cnb.cool 上只会 404。
const GH_MIRRORS = [
  { name: 'daocloud', wrap: (u) => 'https://files.m.daocloud.io/' + u.replace(/^https?:\/\//, '') },
  { name: 'ghfast', wrap: (u) => 'https://ghfast.top/' + u },
  { name: 'gh-proxy', wrap: (u) => 'https://gh-proxy.com/' + u },
  { name: '直连', wrap: (u) => u }
];
const CNB_MIRRORS = [{ name: 'CNB 直连', wrap: (u) => u }];
const MIRRORS = SOURCE === 'cnb' ? CNB_MIRRORS : GH_MIRRORS;

function fail(msg) {
  console.error('错误：' + msg);
  process.exit(1);
}

function mb(n) { return (n / 1048576).toFixed(1) + ' MB'; }
function rate(bps) {
  if (bps >= 1048576) return mb(bps) + '/s';
  if (bps >= 1024) return (bps / 1024).toFixed(0) + ' KB/s';
  return bps.toFixed(0) + ' B/s';
}
function sleep(ms) { return new Promise((r) => setTimeout(r, ms)); }

function cnbAssetUrl(tag, name) {
  return CNB_BASE + '/' + CNB_REPO + '/-/releases/download/' +
    encodeURIComponent(tag) + '/' + name.split('/').map(encodeURIComponent).join('/');
}

// 断点续传要带 Range 头，重定向到签名地址时也得一路带着，否则续传变成从头下
function request(url, redirects, withAuth, rangeFrom) {
  return new Promise((resolve, reject) => {
    const lib = url.indexOf('https:') === 0 ? https : http;
    const headers = { 'User-Agent': 'ikuai-release-sync' };
    if (GH_TOKEN && withAuth && SOURCE === 'github') headers.Authorization = 'token ' + GH_TOKEN;
    if (rangeFrom > 0) headers.Range = 'bytes=' + rangeFrom + '-';
    const req = lib.get(url, { headers }, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        res.resume();
        if (!redirects) return reject(new Error('重定向次数过多: ' + url));
        return resolve(request(res.headers.location, redirects - 1, withAuth, rangeFrom));
      }
      if (res.statusCode !== 200 && res.statusCode !== 206) {
        let body = '';
        res.on('data', (c) => { body += c; });
        res.on('end', () => {
          reject(new Error('HTTP ' + res.statusCode + ' ' + url + '\n' + body.slice(0, 300)));
        });
        return;
      }
      resolve(res);
    });
    req.on('error', reject);
    req.setTimeout(60000, () => req.destroy(new Error('请求超时: ' + url)));
  });
}

function readText(url) {
  return request(url, 5, true).then((res) => new Promise((resolve, reject) => {
    let body = '';
    res.setEncoding('utf8');
    res.on('data', (c) => { body += c; });
    res.on('end', () => resolve(body));
    res.on('error', reject);
  }));
}

// cnb 源专用：Range: bytes=1- 只为拿 Content-Range 里的真实总长，拿到头就断开。
// 206 时 Content-Range 形如 "bytes 1-12345/12346"；服务端忽略 Range 时退回 Content-Length。
function probeSize(url) {
  return request(url, 5, false, 1).then((res) => new Promise((resolve, reject) => {
    const cr = String(res.headers['content-range'] || '');
    const cl = res.headers['content-length'];
    let size = 0;
    if (res.statusCode === 206) {
      const m = /\/(\d+)\s*$/.exec(cr);
      if (m) size = Number(m[1]);
      if (!size && cl) size = Number(cl) + 1; // bytes=1- 时响应体恰好少 1 字节
    } else if (cl) {
      size = Number(cl); // 服务端没给 206，Content-Length 就是完整长度
    }
    res.destroy();
    if (!size || !Number.isFinite(size)) {
      return reject(new Error('无法从 Content-Range 取文件大小（' + cr + '）: ' + url));
    }
    resolve(size);
  }));
}

// 反代常把错误页以 200 返回；再按扩展名验魔数，避免把 HTML 当 .deb / .fpk 传上去。
const HEADER_RULES = [
  { ext: '.deb', magic: (b) => b.length >= 8 && b.slice(0, 8).toString('latin1') === '!<arch>\n', want: '!<arch>\\n' },
  { ext: '.fpk', magic: (b) => b.length >= 2 && b[0] === 0x1f && b[1] === 0x8b, want: '1f 8b' }
];

function verifyHeader(dest, name) {
  let fd;
  try {
    fd = fs.openSync(dest, 'r');
    const buf = Buffer.alloc(16);
    const n = fs.readSync(fd, buf, 0, buf.length, 0);
    const head = buf.slice(0, n);
    if (/^\s*(<!doctype\b|<html\b|<\?xml\b|<title\b)/i.test(head.toString('utf8', 0, 200))) {
      throw new Error('落盘内容是 HTML 错误页（反代返回 200），不是附件');
    }
    const lower = name.toLowerCase();
    for (const rule of HEADER_RULES) {
      if (lower.endsWith(rule.ext) && !rule.magic(head)) {
        throw new Error('文件头不是合法的 ' + rule.ext + '（期望 ' + rule.want + '）');
      }
    }
  } finally {
    if (fd !== undefined) fs.closeSync(fd);
  }
}

function downloadOnce(url, dest, from, name) {
  return request(url, 5, false, from).then((res) => new Promise((resolve, reject) => {
    // 只有服务端确认 206 才续写，否则截断重来
    const append = from > 0 && res.statusCode === 206;
    const out = fs.createWriteStream(dest, { flags: append ? 'a' : 'w' });
    let written = append ? from : 0;
    let lastAt = Date.now();
    let lastBytes = written;
    let done = false;
    let lowStreak = 0;

    function abort(err) {
      if (done) return;
      done = true;
      out.destroy();
      res.destroy();
      reject(err);
    }

    res.on('data', (chunk) => {
      written += chunk.length;
      const now = Date.now();
      if (now - lastAt >= 5000) {
        const bps = (written - lastBytes) / ((now - lastAt) / 1000);
        console.log('    ' + mb(written) + '  ' + rate(bps));
        // 15 秒持续低于 30 KB/s 就换源：慢而不断的连接比断掉更耗时间
        lowStreak = bps < 30 * 1024 ? lowStreak + 1 : 0;
        if (lowStreak >= 3) {
          const err = new Error('速度过低（' + rate(bps) + '）');
          err.slow = true;
          abort(err);
          return;
        }
        lastAt = now;
        lastBytes = written;
      }
    });
    res.on('error', abort);
    res.on('aborted', () => abort(new Error('连接被中断')));
    out.on('error', abort);
    out.on('finish', () => {
      if (done) return;
      try {
        verifyHeader(dest, name);
      } catch (err) {
        try { fs.unlinkSync(dest); } catch (e) { /* 文件可能已被移走 */ }
        done = true;
        reject(err);
        return;
      }
      done = true;
      resolve(written);
    });
    res.pipe(out);
  }));
}

// 单个文件：慢源立刻换，普通失败每两次换源；累计最多 8 次，每次从已落盘字节续传。
function downloadFile(url, dest, expectedSize, name) {
  let mirror = 0;
  let tries = 0;
  function step() {
    const from = fs.existsSync(dest) ? fs.statSync(dest).size : 0;
    if (expectedSize > 0 && from === expectedSize) {
      console.log('  已完整（' + mb(from) + '）');
      return Promise.resolve();
    }
    if (expectedSize > 0 && from > expectedSize) fs.unlinkSync(dest); // 上次写了脏数据
    return downloadOnce(MIRRORS[mirror].wrap(url), dest, from, name).then((written) => {
      if (expectedSize > 0 && written !== expectedSize) {
        throw new Error('大小不符：' + written + ' != ' + expectedSize);
      }
      console.log('  完成 ' + mb(written) + '（' + MIRRORS[mirror].name + '）');
    }).catch((err) => {
      tries++;
      const now = fs.existsSync(dest) ? fs.statSync(dest).size : 0;
      console.log('  中断：' + (err && err.message ? err.message : err) +
        '，已下 ' + mb(now) + '，第 ' + tries + ' 次');
      if (tries >= 8) throw new Error('下载失败（重试 ' + tries + ' 次）：' + url);
      if ((err && err.slow) || tries % 2 === 0) {
        if (mirror < MIRRORS.length - 1) {
          mirror++;
          console.log('  切换下载源 → ' + MIRRORS[mirror].name);
        }
      }
      return sleep(1500).then(step);
    });
  }
  return step();
}

// 把某一整节（"## 标题" 到下一个 "## "）的内容换成 replacement，标题保留
function replaceSection(text, title, replacement) {
  const out = [];
  let inside = false;
  for (const line of text.split('\n')) {
    if (/^##\s+/.test(line)) {
      inside = line.trim() === '## ' + title;
      out.push(line);
      if (inside) { out.push(''); out.push(replacement); }
      continue;
    }
    if (!inside) out.push(line);
  }
  return out.join('\n');
}

// GitHub markdown → Gitee 正文 HTML（仅 github 源需要 marked；容器里没装也能跑 cnb 源）。
// 保留：预发布提示 / 发布信息 / 下载 / 校验 / 更新内容（标题）；
// 「更新内容」的明细换成一句指引 —— 完整清单在 GitHub，超限附件也只在 GitHub 提供。
function renderBody(md) {
  let marked;
  try {
    marked = require('marked');
  } catch (e) {
    fail('github 源需要 marked 做 markdown→HTML：请先 npm install marked');
  }
  let html = marked.parse(replaceSection(md, '更新内容',
    '> 更新内容与超过 100MB 的附件（如 AppImage）请前往 GitHub Release 查看。'));
  // 只留链接文字：Gitee 页面自带附件列表，正文里的 GitHub 地址点了也是跳走
  html = html.replace(
    /<a\b[^>]*\bhref="([^"]*)"[^>]*>([\s\S]*?)<\/a>/g,
    (m, url, text) => text.replace(/<[^>]+>/g, '').trim()
  ).replace(/<a\b[^>]*>\s*<\/a>/g, '');
  console.log('正文：' + Buffer.byteLength(html) + ' 字节 HTML（更新内容已改为指引）');
  return html;
}

// cnb 源正文：全程不碰 GitHub API，所以没有 release.body 可用，直接本地拼 HTML。
function renderLocalBodyHtml(tag, pre) {
  const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  const url = 'https://cnb.cool/' + CNB_REPO + '/-/releases/tag/' + encodeURIComponent(tag);
  const parts = [];
  if (pre) {
    parts.push('<h2>⚠️ 预发布版本</h2>',
      '<blockquote><p>这是预发布版本，可能包含未充分测试的功能，不建议用于生产环境。</p></blockquote>');
  }
  parts.push(
    '<h2>发布信息</h2>',
    '<table><thead><tr><th>项目</th><th>内容</th></tr></thead><tbody>',
    '<tr><td>版本号</td><td>' + esc(tag) + '</td></tr>',
    '<tr><td>产物来源</td><td>CNB Release（' + esc(CNB_REPO) + '）</td></tr>',
    '<tr><td>发布类型</td><td>' + (pre ? '🚧 预发布版本 (Pre-release)' : '✅ 正式发布版本 (Stable)') + '</td></tr>',
    '</tbody></table>',
    '<h2>下载</h2>',
    '<blockquote><p>附件与 ' + esc(tag) + ' 在 CNB 的构建产物一致；更新内容请前往 ' +
      '<a href="' + esc(url) + '">CNB Release</a> 查看。</p></blockquote>'
  );
  return parts.join('\n');
}

// 可选：Gitee release 插件把正文当 KEY=VALUE 参数、再当相对路径 open。
// 裸 = 会被当分隔符；单段超过 255 字节插件会崩。压成单行、转义 =、每 200 字节插 <br/>。
// 插入时避开 HTML 标签内部，防止把 <a href="..."> 切断。
function flattenHtml(html) {
  let s = String(html).replace(/\r?\n/g, ' ').replace(/[ \t]{2,}/g, ' ').trim();
  s = s.replace(/=/g, '&#61;');
  let out = '';
  let bytes = 0;
  let inTag = false;
  for (const ch of s) {
    if (ch === '<') inTag = true;
    out += ch;
    bytes += Buffer.byteLength(ch, 'utf8');
    if (ch === '>') inTag = false;
    if (bytes >= 200 && !inTag) { out += '<br/>'; bytes = 0; }
  }
  return out;
}

function normalizeTag(raw) {
  const s = String(raw).trim();
  if (/^nightly$/i.test(s)) return 'nightly';
  return (s[0] === 'v' || s[0] === 'V') ? s : 'v' + s;
}

// 与 release-changelog.sh 同口径：只认合法版本 tag，排除 v1.0.44.rc1 这种历史点分隔写法。
function parseTag(t) {
  const m = /^[vV]?(\d+)\.(\d+)\.(\d+)(?:-(rc|beta|alpha|nightly)(?:[.-]\d+)*)?$/i.exec(t);
  if (!m) return null;
  const channel = (m[4] || '').toLowerCase();
  const rank = { '': 5, rc: 4, beta: 3, alpha: 2, nightly: 1 }[channel] || 0;
  const nums = m[0].match(/\d+/g) || [];
  return {
    nums: [Number(m[1]), Number(m[2]), Number(m[3])],
    rank,
    seq: Number(nums[nums.length - 1] || 0),
    full: t
  };
}
function compareTag(a, b) {
  const pa = parseTag(a), pb = parseTag(b);
  for (let i = 0; i < 3; i++) {
    if (pa.nums[i] !== pb.nums[i]) return pa.nums[i] - pb.nums[i];
  }
  if (pa.rank !== pb.rank) return pa.rank - pb.rank; // 同 X.Y.Z：正式版 > rc > beta > alpha > nightly
  if (pa.seq !== pb.seq) return pa.seq - pb.seq;    // 同渠道：序号 / 日期越大越新
  return pa.full.localeCompare(pb.full, undefined, { numeric: true });
}

// --resolve-tag：VERSION 为空时由 shell 调用，只往 stdout 写一个 tag。
async function resolveLatestTag() {
  if (SOURCE === 'github') {
    const rel = JSON.parse(await readText(GH_API + '/releases/latest'));
    const tag = String(rel.tag_name || '').trim();
    if (!tag) fail('GitHub 最新 Release 没有 tag_name，无法判定版本');
    return tag;
  }

  // cnb 源：本地 tag 优先；镜像仓库没带 tag 时退回 ls-remote 读 CNB 仓库的 tag 列表。
  // 两条路都不碰 GitHub / CNB 的 Release API（CNB API 匿名 401）。
  const { execFileSync } = require('child_process');
  const run = (args) => {
    try {
      return execFileSync('git', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] });
    } catch (e) {
      return '';
    }
  };
  let tags = run(['tag', '-l', 'v[0-9]*']);
  if (!tags.trim()) {
    const remote = run(['ls-remote', '--tags', 'https://cnb.cool/' + CNB_REPO + '.git', 'refs/tags/v*']);
    tags = remote.split('\n').map((line) => (line.split('\t')[1] || '').trim())
      .filter(Boolean).map((s) => s.replace(/^refs\/tags\//, '')).join('\n');
  }
  const list = tags.split('\n').map((s) => s.trim())
    .filter((s) => parseTag(s) !== null);
  if (!list.length) fail('无法确定最新 tag：本地与 CNB 远端都没有版本 tag');
  list.sort(compareTag);
  return list[list.length - 1];
}

async function main() {
  // 容器启动时工作目录可能已被删除（日志里的 shell-init getcwd 报错），先兜一下
  try { process.cwd(); } catch (e) { process.chdir('/'); }

  if (process.argv.indexOf('--resolve-tag') !== -1) {
    process.stdout.write((await resolveLatestTag()) + '\n');
    return;
  }

  if (!fs.existsSync(OUT_DIR)) fs.mkdirSync(OUT_DIR, { recursive: true });

  const raw = (process.env.RELEASE_VERSION || '').trim();
  let tag = raw ? normalizeTag(raw) : '';
  console.log('下载源: ' + SOURCE + (SOURCE === 'cnb' ? '（' + CNB_REPO + '）' : '（GitHub）'));
  console.log('版本号: ' + (tag || '未指定，先查最新 tag'));
  if (!tag) {
    tag = await resolveLatestTag();
    console.log('自动判定版本：' + tag);
  }
  let ver = tag.replace(/^v/i, '');

  let assets = [];
  let rel = null;
  let totalBytes = 0;
  const skipped = [];

  if (SOURCE === 'cnb') {
    // 固定清单 + Range 探测真实大小：看不到 GitHub 元数据，也不看。
    console.log('CNB 固定附件 ' + CNB_FILES.length + ' 个，用 Range: bytes=1- 探测真实大小');
    const probed = await Promise.all(CNB_FILES.map(async (name) => ({
      name,
      url: cnbAssetUrl(tag, name),
      size: await probeSize(cnbAssetUrl(tag, name))
    })));
    // 跳过规则和 github 源一致：单文件超 100MB 连下载都不做
    probed.forEach((a) => {
      if (a.size > MAX_FILE) {
        skipped.push(a.name + '（' + mb(a.size) + ' 超过 Gitee 单附件 100MB，跳过该文件）');
      }
    });
    assets = probed.filter((a) => a.size <= MAX_FILE);
    if (!assets.length) fail('过滤后没有可上传 Gitee 的附件');
    skipped.forEach((s) => console.log('  跳过 ' + s));
    totalBytes = assets.reduce((s, a) => s + a.size, 0);
  } else {
    const relUrl = raw
      ? GH_API + '/releases/tags/' + encodeURIComponent(tag)
      : GH_API + '/releases/latest';
    rel = JSON.parse(await readText(relUrl));
    if (!raw) {
      tag = String(rel.tag_name || '').trim();
      if (!tag) fail('GitHub 最新 Release 没有 tag_name，无法判定版本');
      ver = tag.replace(/^v/i, '');
      console.log('自动判定版本：' + tag);
    }

    // ── 附件过滤：唯一规则是单文件体积，超 100MB 只跳过它自己 ──
    const all = rel.assets || [];
    if (!all.length) fail('GitHub Release ' + tag + ' 没有附件');
    assets = all.filter((a) => {
      if ((a.size || 0) > MAX_FILE) {
        skipped.push(a.name + '（' + mb(a.size || 0) + ' 超过 Gitee 单附件 100MB，跳过该文件）');
        return false;
      }
      return true;
    }).map((a) => ({ name: a.name, url: a.browser_download_url, size: a.size || 0 }));
    if (!assets.length) fail('过滤后没有可上传 Gitee 的附件');
    totalBytes = assets.reduce((s, a) => s + a.size, 0);
    skipped.forEach((s) => console.log('  跳过 ' + s));
  }

  console.log('需要下载并上传 ' + assets.length + ' 个（' + mb(totalBytes) + '）');
  if (totalBytes > MAX_TOTAL) {
    fail('待上传 ' + mb(totalBytes) + ' 超过安全阈值 ' + mb(MAX_TOTAL) +
      '（Gitee 仓库附件总量 1GB，含历史发行版）。请先清理旧 Release 的附件');
  }

  // ── 下载（3 路并发；同一发布只用上面选定的一个源）──
  const CONCURRENCY = 3;
  let seq = 0;
  const total = assets.length;
  const queue = assets.slice();
  function worker() {
    if (!queue.length) return Promise.resolve();
    const asset = queue.shift();
    seq++;
    console.log('[' + seq + '/' + total + '] ' + asset.name + '（' + mb(asset.size || 0) + '）');
    return downloadFile(asset.url, OUT_DIR + '/' + asset.name, asset.size, asset.name).then(worker);
  }
  const pool = [];
  for (let i = 0; i < Math.min(CONCURRENCY, queue.length); i++) pool.push(worker());
  await Promise.all(pool);

  // ── 正文与预发布判定 ──
  // 预发布只认版本号后缀（shell 已用 resolve-prerelease.sh 判过一轮），github 源再叠加
  // Release 元数据里的 prerelease / 正文关键词；cnb 源没有元数据，绝不去 GitHub 取。
  const body = rel ? String(rel.body || '')
    .replace(/\r\n/g, '\n')
    .split('https://github.com/dtapps/ikuai').join('https://gitee.com/dtapps/ikuai')
    .trim() : '';
  const preByTag = /[-.](rc|beta|alpha|nightly|pre|preview)\d*(\.|\b)/i.test(ver) || /^nightly$/i.test(raw);
  const preByBody = /(预发布|测试版|抢先版|pre-?release|release candidate)/i.test(body);
  const pre = PRE_FROM_SHELL || preByTag || (rel ? (rel.prerelease === true || preByBody) : false);
  console.log('预发布：' + pre + '（shell=' + PRE_FROM_SHELL +
    '，tag 后缀=' + preByTag + (rel ? '，Release prerelease=' + rel.prerelease + '，正文关键词=' + preByBody : '') + '）');
  const bodyHtml = rel ? renderBody(body || ('iKuai ' + tag)) : renderLocalBodyHtml(tag, pre);
  const bodyFlat = flattenHtml(bodyHtml);

  // ── 写清单，交给发布脚本 ──
  const manifest = {
    tag,
    ver,
    prerelease: pre,
    releaseName: 'iKuai ' + tag + (pre ? ' (预发布)' : ''),
    targetCommitish: rel ? String(rel.target_commitish || 'master') : 'master',
    bodyHtml,
    bodyFlat,
    downloadSource: SOURCE,
    outDir: OUT_DIR,
    totalBytes,
    files: assets.map((a) => ({ name: a.name, size: a.size, path: OUT_DIR + '/' + a.name })),
    skipped
  };
  fs.writeFileSync(MANIFEST, JSON.stringify(manifest, null, 2) + '\n', 'utf8');

  console.log('---- 下载完成 ----');
  console.log('清单：' + MANIFEST + '（' + manifest.files.length + ' 个文件，' + mb(totalBytes) + '，来源 ' + SOURCE + '）');
  manifest.files.forEach((f) => console.log('  - ' + f.name + ' ' + mb(f.size)));
}

main().catch((err) => fail(err && err.message ? err.message : String(err)));
