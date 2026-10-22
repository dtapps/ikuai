import { defineConfig } from 'vitest/config'

// 配置说明见 docs/coverage-node.md。三个关键点：
// 1. 本项目无 vite.config（纯 HTML/CSS/JS + htmx），故不需要 mergeConfig。
// 2. 被测代码是「浏览器全局脚本」（挂 window/document/htmx，无模块导出），
//    因此 environment 必须用 happy-dom 而非 node。
// 3. 被测源码在前端包之外（cmd/backend/static/js）。覆盖率 glob 逃不出 vitest 的
//    root（实测 include: ['../backend/...'] 会匹配到 0 个文件），
//    因此把 root 上移到 cmd/，让测试与源码都落在根内。
//    注意：测试文件里的相对 import 以「文件自身」为基准，不受 root 影响。
export default defineConfig({
  root: '..',
  test: {
    environment: 'happy-dom',
    globals: true,
    setupFiles: ['./frontend/test/setup.ts'],
    include: ['frontend/test/**/*.test.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['lcov', 'text', 'json-summary'],
      reportsDirectory: './frontend/coverage',
      include: [
        'backend/static/js/**/*.js',
      ],
      exclude: [
        'backend/static/libs/**', // 第三方 htmx，不计入
      ],
      // 全量度量：未被任何测试 import 的文件按 0% 计入分母，指标不虚高
      all: true,
    },
  },
})
