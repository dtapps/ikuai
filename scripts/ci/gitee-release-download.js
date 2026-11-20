#!/usr/bin/env node
'use strict';

// 从 CNB（默认）或 GitHub Release 下载产物到 assets/，并写出发布清单 gitee-release.json。
//
// DOWNLOAD_SOURCE=cnb|github（默认 cnb）决定同一次发布只从某一个平台搬附件，绝不混用：
// 包里注入了 RepoSource，客户端据此选升级通道，混源等于随机分配升级通道。
//
// cnb（默认）：
//   - 有令牌（IKUAI_CNB_TOKEN）→ 走 CNB OpenAPI 元数据：拿到权威附件清单 + 精确字节数，
//     下载地址用 asset.url（api.cnb.cool 的「程序化下载 URL」）。私有仓库只有这条能下：
//     cnb.cool 的网页下载地址对私有附件一律 404（官方 issue #2675）。
//   - 没令牌 → 附件名固定（CNB 的 git:release 上传 release/*，见 .cnb/workflows/release.yml），
//     下载地址 https://cnb.cool/<repo>/-/releases/download/<tag>/<文件名>，
//     大小用 Range: bytes=1- 从 Content-Range 读真实总长 —— 各平台自己编译，同版本
//     字节数不同，绝不能复用 GitHub 的 asset.size。
//   - 正文本地生成；全程不碰 GitHub API。
// github：
//   - 清单 / 大小 / 正文取 GitHub Release 元数据，附件用 browser_download_url；
//   - 公开仓库：下载经 daocloud / ghfast.top / gh-proxy.com / 直连 四级回退；
//   - 私有仓库：加速代理是匿名公开代理，拿不到本仓库的附件，只会一直 404 ——
//     自动改成「直连 + Authorization 头」；直连地址鉴权失败时再改走
//     GitHub API 资产端点（Accept: application/octet-stream）兜底。
//     私有仓库的附件只有这两条路，加速代理无解。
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
//   CNB_API_BASE          CNB OpenAPI 根，默认 https://api.cnb.cool
//   CNB_ASSETS            可选，逗号分隔附件名，覆盖下方固定清单
//   IKUAI_CNB_TOKEN       可选，CNB 访问令牌（需 repo-release:r）；
//                         私有 CNB 仓库下载附件时必须带它
//   IKUAI_GITHUB_TOKEN    可选，避开 api.github.com 匿名限流；
//                         私有仓库下载附件时必须带它（只有直连 GitHub 会带上）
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
const CNB_API_BASE = (process.env.CNB_API_BASE || process.env.CNB_API_ENDPOINT || 'https://api.cnb.cool')
  .trim().replace(/\/$/, '');
const CNB_TOKEN = (process.env.IKUAI_CNB_TOKEN || '').trim();
const MAX_FILE = Number(process.env.MAX_FILE_BYTES || 100 * 1024 * 1024);
const MAX_TOTAL = Number(process.env.MAX_TOTAL_BYTES || 800 * 1024 * 1024);

const rawSource = (process.env.DOWNLOAD_SOURCE || '').trim().toLowerCase();
if (rawSource && rawSource !== 'cnb' && rawSource !== 'github') {
  console.error('错误：DOWNLOAD_SOURCE 只能是 cnb 或 github，收到：' + rawSource);
  process.exit(1);
}
const SOURCE = rawSource || 'cnb'; // 空值按 cnb 处理，与 shell 层归一化口径一致
const PRE_FROM_SHELL = /^(true|1)$/i.test((process.env.PRERELEASE || '').trim());

// CNB Release 上传的是 dist/ 下按后缀挑出的产物（6 个压缩包 + 8 个 Linux 系统包
// + 校验和），固定清单是 cnb 源能「不碰 API」的前提：没有元数据接口可以列附件。
const CNB_ASSETS_DEFAULT = [
  'ikuai-linux-amd64.tar.gz',
  'ikuai-linux-arm64.tar.gz',
  'ikuai-windows-amd64.zip',
  'ikuai-windows-arm64.zip',
  'ikuai-darwin-amd64.tar.gz',
  'ikuai-darwin-arm64.tar.gz',
  'ikuai-linux-amd64.deb',
  'ikuai-linux-arm64.deb',
  'ikuai-linux-amd64.rpm',
  'ikuai-linux-arm64.rpm',
  'ikuai-linux-amd64.apk',
  'ikuai-linux-arm64.apk',
  'ikuai-linux-amd64.pkg.tar.zst',
  'ikuai-linux-arm64.pkg.tar.zst',
  'SHA256SUMS'
];
const CNB_ASSETS = (process.env.CNB_ASSETS || '')
  .split(',').map((s) => s.trim()).filter(Boolean);
const CNB_FILES = CNB_ASSETS.length ? CNB_ASSETS : CNB_ASSETS_DEFAULT;

// 境内直连 GitHub 资产只有 10~30 KB/s 且常被掐断，所以先走代理镜像，直连只做兜底。
// cnb 源只有一条直连线：那几个镜像都是 GitHub 代理，套到 cnb.cool 上只会 404。
//
// auth 标记：这个源要不要带 Authorization 头。
//   加速代理是第三方公开服务，不能把 token 发过去（既是泄漏，也因为代理本来就没有
//   本仓库的凭据，私有仓库的附件它必然下不到）。
//   只有「直连 github.com / api.github.com」才允许带 token。
const GH_MIRRORS = [
  { name: 'daocloud', wrap: (u) => 'https://files.m.daocloud.io/' + u.replace(/^https?:\/\//, ''), auth: false },
  { name: 'ghfast', wrap: (u) => 'https://ghfast.top/' + u, auth: false },
  { name: 'gh-proxy', wrap: (u) => 'https://gh-proxy.com/' + u, auth: false },
  { name: '直连', wrap: (u) => u, auth: true }
];
// 私有仓库：只剩直连一条路（加速代理对私有附件一律 404，试它们只是白等超时）
const GH_MIRRORS_PRIVATE = [
  { name: '直连(Token)', wrap: (u) => u, auth: true }
];
const CNB_MIRRORS = [{ name: 'CNB 直连', wrap: (u) => u, auth: true }];
let MIRRORS = SOURCE === 'cnb' ? CNB_MIRRORS : GH_MIRRORS;

// 只有平台自己的域名才允许收到 Authorization 头。
// GitHub：附件下载会 302 到 objects.githubusercontent.com 的签名地址，那里不需要 token，
//         带上等于把 token 交出去（而且签名 URL 本身带凭据，多余）。
// CNB：OpenAPI 下载地址会 302 到有时效的对象存储地址，同样不需要（也不该）带 token。
const GH_TRUSTED_HOSTS = new Set(['github.com', 'api.github.com', 'uploads.github.com']);
const CNB_TRUSTED_HOSTS = new Set([hostOf(CNB_BASE), hostOf(CNB_API_BASE)].filter(Boolean));

function hostOf(url) {
  try {
    return new URL(url).host;
  } catch (e) {
    return '';
  }
}

// GH_API 指向自建 GitHub（Enterprise）时，它自己的域名同样要信任
const GH_API_HOST = hostOf(GH_API);
if (GH_API_HOST) GH_TRUSTED_HOSTS.add(GH_API_HOST);

// CNB 访问令牌按 OpenAPI 的约定用 Bearer 前缀；部署令牌则是裸令牌（官方 issue #2675
// 的示例是 `Authorization: <令牌>`）。先用 Bearer，遇到 401 再换成裸令牌重试一次。
let CNB_AUTH_RAW = false;

// 按来源给出鉴权头；目标域名不在受信列表里就不给（跨域重定向到 CDN 时自动摘掉）。
function authHeaderFor(url) {
  const host = hostOf(url);
  if (!host) return null;
  if (SOURCE === 'github' && GH_TOKEN && GH_TRUSTED_HOSTS.has(host)) {
    return 'token ' + GH_TOKEN;
  }
  if (SOURCE === 'cnb' && CNB_TOKEN && CNB_TRUSTED_HOSTS.has(host)) {
    return (CNB_AUTH_RAW ? '' : 'Bearer ') + CNB_TOKEN;
  }
  return null;
}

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

// CNB 网页下载地址（公开仓库匿名可下；私有仓库对它一律 404）
function cnbAssetUrl(tag, name) {
  return CNB_BASE + '/' + CNB_REPO + '/-/releases/download/' +
    encodeURIComponent(tag) + '/' + name.split('/').map(encodeURIComponent).join('/');
}

// CNB OpenAPI 附件清单（带令牌时用）：
//   GET {CNB_API_BASE}/{repo}/-/releases/tags/{tag}
//   访问令牌需带 repo-release:r 权限（CNB OpenAPI 的 swagger 明确写了）。
//   返回的附件里：
//     asset.url              —— API 下载地址（api.cnb.cool，程序化下载用）
//     asset.browser_download_url —— 浏览器下载地址（cnb.cool，用户直接访问用）
//     asset.size             —— 精确字节数
//   私有仓库只有 asset.url 能下到附件：网页地址对私有附件一律 404（官方 issue #2675）。
async function listCnbAssets(tag) {
  const relUrl = CNB_API_BASE + '/' + CNB_REPO + '/-/releases/tags/' + encodeURIComponent(tag);
  let rel;
  try {
    rel = JSON.parse(await readText(relUrl, { Accept: 'application/vnd.cnb.api+json' }));
  } catch (e) {
    fail('读取 CNB Release 元数据失败：' + (e && e.message ? e.message : e) +
      '（私有仓库需要配置 IKUAI_CNB_TOKEN，且令牌要有 repo-release:r 权限）');
  }
  const all = (rel && rel.assets) || [];
  if (!all.length) fail('CNB Release ' + tag + ' 没有附件');
  console.log('CNB OpenAPI 元数据：' + all.length + ' 个附件（精确大小，无需探测）');
  return all.map((a) => ({
    name: a.name,
    // 候选地址：API 地址优先（私有仓库唯一可用），网页地址兜底
    cands: [
      { url: a.url },
      { url: a.browser_download_url }
    ].filter((c) => !!c.url),
    size: Number(a.size) || 0
  }));
}

// CNB 附件清单（无令牌时）：固定清单 + Range 探测真实大小。
// 固定清单是 cnb 源能「不碰 API」的前提：没有元数据接口可以列附件。
async function listCnbAssetsAnonymous(tag) {
  console.log('CNB 固定附件 ' + CNB_FILES.length + ' 个，用 Range: bytes=1- 探测真实大小' +
    '（未配置 IKUAI_CNB_TOKEN，私有仓库会取不到）');
  const probed = [];
  for (const name of CNB_FILES) {
    const web = cnbAssetUrl(tag, name);
    let size = 0;
    let errMsg = '';
    for (const u of [web]) {
      try {
        size = await probeSize(u);
        break;
      } catch (e) {
        errMsg = (e && e.message) ? e.message : String(e);
      }
    }
    if (!size) {
      fail('探测 CNB 附件大小失败：' + name + '（' + errMsg + '）' +
        '；私有仓库需要配置 IKUAI_CNB_TOKEN');
    }
    probed.push({ name, cands: [{ url: web }], size });
  }
  return probed;
}

// 断点续传要带 Range 头，重定向到签名地址时也得一路带着，否则续传变成从头下
// withAuth：本次请求允许带 Authorization（还要看目标域名在不在受信列表里）
// extraHeaders：额外的请求头（API 资产端点要 Accept: application/octet-stream）
function request(url, redirects, withAuth, rangeFrom, extraHeaders) {
  return new Promise((resolve, reject) => {
    const lib = url.indexOf('https:') === 0 ? https : http;
    const headers = { 'User-Agent': 'ikuai-release-sync' };
    // token 只发给平台自己的域名：重定向到 CDN（跨域）时自动摘掉
    if (withAuth) {
      const auth = authHeaderFor(url);
      if (auth) headers.Authorization = auth;
    }
    if (extraHeaders) Object.assign(headers, extraHeaders);
    if (rangeFrom > 0) headers.Range = 'bytes=' + rangeFrom + '-';
    const req = lib.get(url, { headers }, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        res.resume();
        if (!redirects) return reject(new Error('重定向次数过多: ' + url));
        return resolve(request(res.headers.location, redirects - 1, withAuth, rangeFrom, extraHeaders));
      }
      if (res.statusCode !== 200 && res.statusCode !== 206) {
        let body = '';
        res.on('data', (c) => { body += c; });
        res.on('end', () => {
          const err = new Error('HTTP ' + res.statusCode + ' ' + url + '\n' + body.slice(0, 300));
          err.status = res.statusCode; // 调用方据此判断要不要换下载途径
          reject(err);
        });
        return;
      }
      resolve(res);
    });
    req.on('error', reject);
    req.setTimeout(60000, () => req.destroy(new Error('请求超时: ' + url)));
  });
}

function readText(url, extraHeaders) {
  return request(url, 5, true, 0, extraHeaders).then((res) => new Promise((resolve, reject) => {
    let body = '';
    res.setEncoding('utf8');
    res.on('data', (c) => { body += c; });
    res.on('end', () => resolve(body));
    res.on('error', reject);
  }));
}

// cnb 源专用：Range: bytes=1- 只为拿 Content-Range 里的真实总长，拿到头就断开。
// 206 时 Content-Range 形如 "bytes 1-12345/12346"；服务端忽略 Range 时退回 Content-Length。
// withAuth=true：私有仓库要带 IKUAI_CNB_TOKEN 才拿得到附件。
function probeSize(url) {
  return request(url, 5, true, 1).then((res) => new Promise((resolve, reject) => {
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

// 一次下载尝试。
// opts.auth：是否允许带 Authorization（还要看目标域名在不在 GH_TRUSTED_HOSTS 里）
// opts.headers：额外请求头（API 资产端点要 Accept: application/octet-stream）
function fetchToFile(url, dest, from, name, opts) {
  const o = opts || {};
  return request(url, 5, !!o.auth, from, o.headers).then((res) => new Promise((resolve, reject) => {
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

// 单个文件：下载源（MIRRORS）× 候选地址（cands）两层回退。
//   候选地址 = 同一份附件的另一条下载入口，各自可以带自己的请求头：
//     GitHub —— browser_download_url 与 API 资产端点（私有仓库前者鉴权失败时用后者；
//               官方下载私有附件的正规途径：GET /repos/{owner}/{repo}/releases/assets/{id}
//               + Accept: application/octet-stream —— 不带这个头，GitHub 返回的是
//               附件的 JSON 元数据而不是文件本身；服务端会 302 到带签名的 CDN 地址）。
//     CNB    —— api.cnb.cool 的「程序化下载 URL」与 cnb.cool 的「浏览器下载 URL」。
//   只有带鉴权的源（直连）才用候选地址兜底：加速代理不认识 API 地址。
//   慢源立刻换源，普通失败每两次换源；累计最多 8 次尝试，每次从已落盘字节续传。
function downloadFile(cands, dest, expectedSize, name) {
  let mirror = 0;
  let cand = 0;
  let tries = 0;
  function step() {
    const from = fs.existsSync(dest) ? fs.statSync(dest).size : 0;
    if (expectedSize > 0 && from === expectedSize) {
      console.log('  已完整（' + mb(from) + '）');
      return Promise.resolve();
    }
    if (expectedSize > 0 && from > expectedSize) fs.unlinkSync(dest); // 上次写了脏数据
    const m = MIRRORS[mirror];
    const candList = m.auth ? cands : [cands[0]];
    const c = candList[Math.min(cand, candList.length - 1)];
    const url = m.wrap(c.url);
    return fetchToFile(url, dest, from, name, { auth: m.auth, headers: c.headers }).then((written) => {
      if (expectedSize > 0 && written !== expectedSize) {
        throw new Error('大小不符：' + written + ' != ' + expectedSize);
      }
      console.log('  完成 ' + mb(written) + '（' + m.name + '）');
    }).catch((err) => {
      // CNB 令牌格式：OpenAPI 约定用 Bearer，部署令牌则是裸令牌；401 就换一种再试
      if (SOURCE === 'cnb' && err && err.status === 401 && CNB_TOKEN && !CNB_AUTH_RAW) {
        CNB_AUTH_RAW = true;
        console.log('  令牌格式被拒（HTTP 401），改用不带 Bearer 前缀重试');
        return step();
      }
      tries++;
      const now = fs.existsSync(dest) ? fs.statSync(dest).size : 0;
      let hint = '';
      if (SOURCE === 'github' && err && (err.status === 404 || err.status === 403)) {
        hint = '（私有仓库的附件只能直连 GitHub 下载：' +
          'IKUAI_GITHUB_TOKEN 必须已配置且有效，加速代理拿不到私有附件）';
      }
      if (SOURCE === 'cnb' && err && (err.status === 404 || err.status === 403)) {
        hint = '（私有 CNB 仓库的附件只能带 IKUAI_CNB_TOKEN 走 OpenAPI 下载地址，' +
          'cnb.cool 的网页地址对私有附件一律 404）';
      }
      console.log('  中断：' + (err && err.message ? err.message : err) +
        '，已下 ' + mb(now) + '，第 ' + tries + ' 次' + hint);
      if (tries >= 8) throw new Error('下载失败（重试 ' + tries + ' 次）：' + url + hint);
      // 同一个源内还有候选地址 → 先换地址
      if (cand < candList.length - 1) {
        cand++;
        console.log('  换下载地址 → ' + candList[cand].url);
        return sleep(800).then(step);
      }
      // 候选地址都用完了才换源
      if ((err && err.slow) || tries % 2 === 0) {
        if (mirror < MIRRORS.length - 1) {
          mirror++;
          cand = 0;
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
    // 私有仓库的 ls-remote 要凭据：CNB 访问令牌的用户名固定是 cnb、密码填令牌
    // （见 CNB 文档「访问令牌」）。令牌只出现在这一次子进程的参数里，不写日志。
    const host = CNB_BASE.replace(/^https?:\/\//, '').replace(/\/$/, '');
    const remote = run(['ls-remote', '--tags', CNB_TOKEN
      ? 'https://cnb:' + encodeURIComponent(CNB_TOKEN) + '@' + host + '/' + CNB_REPO + '.git'
      : 'https://' + host + '/' + CNB_REPO + '.git', 'refs/tags/v*']);
    tags = remote.split('\n').map((line) => (line.split('\t')[1] || '').trim())
      .filter(Boolean).map((s) => s.replace(/^refs\/tags\//, '')).join('\n');
  }
  const list = tags.split('\n').map((s) => s.trim())
    .filter((s) => parseTag(s) !== null);
  if (!list.length) fail('无法确定最新 tag：本地与 CNB 远端都没有版本 tag');
  list.sort(compareTag);
  return list[list.length - 1];
}

// GitHub 仓库是不是私有：决定附件还能不能走加速代理。
// 私有仓库的附件，公开加速代理（daocloud / ghfast / gh-proxy）没有本仓库的凭据，必然 404；
// 只有「直连 GitHub + Authorization」能下到，所以这里要把镜像列表裁掉。
async function detectPrivateRepo() {
  if (SOURCE !== 'github') return false;
  try {
    const info = JSON.parse(await readText(GH_API));
    const priv = !!(info && info.private === true);
    console.log('GitHub 仓库：' + (priv ? '私有' : '公开') +
      (priv ? '（附件只能直连 + Token 下载，加速代理对私有附件无效）' : '（附件可走加速代理）'));
    return priv;
  } catch (e) {
    // 404 / 401 / 403：匿名看不到（私有仓库）或 token 无效 —— 两种情况都不能靠匿名代理
    const status = e && e.status;
    const assumePrivate = status === 404 || status === 401 || status === 403;
    console.log('⚠ 读不到 GitHub 仓库信息（' + (e && e.message ? e.message : e) + '）' +
      (assumePrivate ? '：按私有仓库处理（只走直连 + Token）' : '：按公开仓库处理'));
    return assumePrivate;
  }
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
    // 有令牌走 OpenAPI 元数据（权威清单 + 精确大小 + 私有仓库可下的地址）；
    // 没令牌退回固定清单 + Range 探测（公开仓库的匿名老路径）
    assets = CNB_TOKEN ? await listCnbAssets(tag) : await listCnbAssetsAnonymous(tag);
    // 跳过规则和 github 源一致：单文件超 100MB 连下载都不做
    assets.forEach((a) => {
      if (a.size > MAX_FILE) {
        skipped.push(a.name + '（' + mb(a.size) + ' 超过 Gitee 单附件 100MB，跳过该文件）');
      }
    });
    assets = assets.filter((a) => a.size <= MAX_FILE);
    if (!assets.length) fail('过滤后没有可上传 Gitee 的附件');
    skipped.forEach((s) => console.log('  跳过 ' + s));
    totalBytes = assets.reduce((s, a) => s + a.size, 0);
  } else {
    // 私有仓库先裁掉加速代理：那些是第三方公开代理，拿不到本仓库的附件
    if (await detectPrivateRepo()) MIRRORS = GH_MIRRORS_PRIVATE;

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
    }).map((a) => ({
      name: a.name,
      // 候选地址：browser_download_url 优先（公开仓库走镜像也用它），
      // 私有仓库鉴权失败时改走 API 资产端点
      cands: [
        { url: a.browser_download_url },
        // API 资产端点必须带 Accept: application/octet-stream，否则返回的是 JSON 元数据
        { url: a.url, headers: { Accept: 'application/octet-stream' } }
      ].filter((c) => !!c.url),
      size: a.size || 0
    }));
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
    return downloadFile(asset.cands, OUT_DIR + '/' + asset.name, asset.size, asset.name).then(worker);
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
