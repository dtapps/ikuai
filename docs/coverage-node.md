# 前端单元测试覆盖率实现（ikuai）

> 原始方案来自 CertFlow（CNB 云原生构建 + `testing:coverage` 内置任务 + vitest）， 但该项目是 Vite/Vue/TS 工程。**ikuai 前端不是**：它是纯 HTML/CSS/JS + htmx + daisyUI， 没有 Vite、没有构建产物、没有 TS、没有 Pinia。因此本文按 ikuai 的实际情况重写， 保留了原方案的骨架（vitest + v8 + CNB 红线门禁）与踩坑结论。

## 背景与目标

- 构建平台是 CNB（cnb.cool），流水线配置在仓库根 `.cnb.yml`，由它 include `.cnb/workflows/*.yml`。
- 使用 CNB 内置任务 `type: testing:coverage` 上报覆盖率：push 走全量红线（`lines`）， pull_request 额外走增量红线（`diffLines`，仅 PR 类事件计算）。
- 与 Go 侧覆盖率**共存**：Go 用 `key: go`，前端用 `key: node`，两份报告各自写入 meta map、各自生成徽章。
- 红线采用「棘轮策略」：初始值贴着当前基线往下留余量，防止误伤，后续随覆盖率提升逐步上调。

### 前端形态（决定了下文所有选择）

| 项           | 实际情况                                                                                |
|--------------|-----------------------------------------------------------------------------------------|
| 前端包       | `cmd/frontend`（package.json、Taskfile.yml、css/input.css）                             |
| 手写 JS 源码 | `cmd/backend/static/js/`，共 4 个文件                                                   |
| 第三方库     | `cmd/backend/static/libs/`（htmx 及其扩展）                                             |
| 模块形态     | 浏览器全局脚本：无 `export`，执行后挂 `window.fragments` / `window.components` / `htmx` |
| 构建         | tailwindcss CLI 编译 CSS，JS **不打包、不转译**，直接以 `<script>` 引入                 |

被测的 4 个文件与可测点：

| 文件                          | 导出到                                   | 可测逻辑                                                  |
|-------------------------------|------------------------------------------|-----------------------------------------------------------|
| `js/fragments/table.js`       | `window.fragments.table`                 | `syncAccountButtons` / `syncTabButtons`（DOM + URL 解析） |
| `js/components/pagination.js` | `window.components.pagination`           | `changePage`（localStorage + Cookie + URL 参数）          |
| `js/htmx-auth-sig.js`         | `htmx.registerExtension('auth-sig', …)`  | 指纹注入与回写                                            |
| `js/htmx-menu-sync.js`        | `htmx.registerExtension('menu-sync', …)` | HX-Trigger 菜单同步                                       |

## 实现步骤

### 第 1 步：安装依赖

```bash
pnpm --dir ./cmd/frontend add -D vitest @vitest/coverage-v8 happy-dom
```

选型说明：

- **vitest 而非 jest**：JS 不打包，jest 的 transform 链（babel/ts-jest）纯属负担；vitest 直接吃原生 ESM。
- **happy-dom 而非 node**：被测代码全部触碰 `window`/`document`/`location`/`htmx`，node 环境下加载即崩。 原方案用 node + 手写 localStorage 桩，是因为它测的是 Pinia store；这里没有 store，只有 DOM 脚本。
- 不需要 `@vue/test-utils`：没有组件，测试直接操作 DOM。

### 第 2 步：创建 vitest.config.mts（放在 cmd/frontend）

```ts
import { defineConfig } from "vitest/config";

// 扫描 / 排除清单由 Makefile「测试覆盖率」节通过环境变量注入（唯一来源），
// 不经过 make 直接跑 vitest 时回退到默认值，行为不变。
// 多个 glob 用空格或逗号分隔。
const list = (value: string | undefined, fallback: string[]) =>
  value ? value.split(/[,\s]+/).filter(Boolean) : fallback;

export default defineConfig({
  // 把 root 上移到 cmd/：被测源码在 cmd/backend/static/js，位于前端包之外。
  // 覆盖率 glob 逃不出 vitest 的 root，实测 include: ['../backend/...'] 会匹配到 0 个文件。
  // 注意：测试文件里的相对 import 以「文件自身」为基准，不受 root 影响。
  root: "..",
  test: {
    environment: "happy-dom",
    globals: true,
    setupFiles: ["./frontend/test/setup.ts"],
    include: list(process.env.VITEST_TEST_INCLUDE, ["frontend/test/**/*.test.ts"]),
    coverage: {
      provider: "v8",
      reporter: ["lcov", "text", "json-summary"],
      reportsDirectory: "./frontend/coverage",
      include: list(process.env.VITEST_COVER_INCLUDE, ["backend/static/js/**/*.js"]),
      exclude: list(process.env.VITEST_COVER_EXCLUDE, ["backend/static/libs/**"]),
      // 全量度量：include 显式列出源码目录，未被测试 import 的文件也按 0% 计入分母
      //（Vitest 5 已移除 coverage.all，全量由 coverage.include 实现）
    },
  },
});
```

清单（测试用例 / 覆盖率源码 / 排除目录）统一定义在 Makefile「测试覆盖率」节的 `NODE_TEST_SCAN` / `NODE_COVER_SCAN` / `NODE_COVER_EXCLUDE`，由 `VITEST_*` 环境变量注入；上面的 fallback 只用于不使用 make、直接跑 pnpm 的场景。

用 `.mts` 而非 `.ts`：消除 Vite 的 `ESM syntax in a file loaded as CommonJS` 警告 （该警告在未来 Vite 大版本会变成默认行为并可能报错）。

### 第 3 步：创建测试环境桩 cmd/frontend/test/setup.ts

happy-dom 已原生提供 `localStorage` / `navigator` / `location` / `Headers`， **不需要**像原方案那样手写存储桩。这里只做噪音控制：

```ts
// 被测源码（htmx 扩展）有大量 console.log 探针，会淹没 vitest 输出；
// console.error 保留可见，避免掩盖真实问题。
console.debug = () => {};
console.log = () => {};
```

### 第 4 步：编写测试

测试目录 `cmd/frontend/test/`，与源码的相对关系是 `../../backend/static/js/...` （从 `cmd/frontend/test/` 上两级到 `cmd/`）。三种形态分别处理：

#### 形态 A：挂 window 的全局脚本（table.js / pagination.js）

直接静态 import 即可，import 时会执行脚本完成挂载：

```ts
// @vitest-environment happy-dom
import "../../backend/static/js/components/pagination.js";

const pagination = (
  window as unknown as {
    components: { pagination: { changePage: (p: number, s: number) => void } };
  }
).components.pagination;
```

#### 形态 B：import 时即调用 htmx 的 IIFE（两个 htmx 扩展）

必须先打桩再动态 import。静态 `import` 会被提升到桩代码之前，导致 `htmx is not defined`：

```ts
const registerExtension = vi.fn((name: string, ext: MenuSyncExtension) => {
  registeredName = name;
  menuSyncExt = ext;
});
vi.stubGlobal("htmx", { registerExtension });

await import("../../backend/static/js/htmx-menu-sync.js"); // 必须是动态 import
```

配套响应桩（源码只读 `status` 与 `headers.get`，不需要真 Response body）：

```ts
function makeResponse(headers: Record<string, string>, status = 200) {
  return { status, headers: new Headers(headers) } as unknown as Response;
}
```

#### 坑 1：vitest 会清空 mock 调用记录

实测：模块加载时 `spy.mock.calls.length === 1`，进入测试体后变成 `0`。 所以**不能**用 `toHaveBeenCalledWith` 断言注册，也不能用 `mock.calls[0]` 取扩展对象， 更不能在 `beforeEach` 里 `mockClear()`。注册信息必须落到普通变量（见上文形态 B）。

#### 坑 2：`location.href` 会触发真实跳转

`changePage` 末尾执行 `location.href = url`。用带访问器的普通对象替换 location， 既阻断导航又能捕获最终赋值：

```ts
vi.stubGlobal("location", {
  origin: ORIGIN,
  get href() {
    return currentHref;
  },
  set href(v: string) {
    assignedHref = v;
  },
} as unknown as Location);
```

注意：对象字面量里不能同时存在数据属性 `href` 和访问器 `href`，必须只写 get/set。

#### 坑 3：`document.cookie` 读不到 path/max-age

getter 按浏览器规范只回 `name=value`，**永不**回 `path`、`max-age` 等属性。 校验属性要用 `vi.spyOn` 的 setter：

```ts
const cookieSet = vi.spyOn(document, "cookie", "set");
pagination.changePage(2, 50);
expect(cookieSet.mock.calls[0][0]).toContain("max-age=2592000");
cookieSet.mockRestore();
```

### 第 5 步：package.json 只保留测试脚本

```json
"scripts": {
  "test": "vitest run"
}
```

覆盖率命令不放在 package.json：`make cover-node` 直接跑 `vitest run --coverage`（扫描 / 排除清单由 Makefile 的 `NODE_*` 变量注入），避免脚本与 Makefile 两处口径；`test` 保留给本地直接跑测试。

### 第 6 步：忽略清单（两处都要）

`.gitignore`（仓库根）忽略覆盖率产物：

```
cmd/frontend/coverage
```

`cmd/frontend/.prettierignore`（前端包级）也要忽略，否则 `pnpm lint` 会把 `coverage/` 下的 html/json 当格式问题报出来，`make check-node` 直接失败：

```
coverage/
```

> 注意 prettier 只读**当前工作目录**下的 `.prettierignore`。仓库根那份服务 `make format-markdown`，管不到 `cmd/frontend` 里的 `pnpm lint`，两处必须分别配。

### 第 7 步：本地门禁接进 check-node

覆盖率命令统一定义在 Makefile「测试覆盖率」节的 `cover-node` / `junit-node`，流水线只写 `script: make cover-node`；同 Go 侧一样不再内联。 但测试本身要成为本地门禁，给 `make check-node` 加一步：

```makefile
	@echo "  -> 运行单元测试..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm test
```

注意这一步之后必须配前端包级 `.prettierignore`（见第 6 步），否则覆盖率产物会让 lint 失败。

### 第 8 步：流水线配置（push 与 PR 各用独立并行流水线）

CNB 语义：事件键下的值是 Pipeline 数组，同事件多个条目 = 多流水线并行； 并入同一 pipeline 的 stages 会串行，不要这样做。

```yaml
"**":
  push:
    # ...既有流水线保持不动...
    # 新增：前端覆盖率流水线（与既有流水线并行）
    - runner:
        tags: cnb:arch:amd64
      docker:
        image: docker.cnb.cool/dtapp/golang # 复用已预装 Node + pnpm 的构建环境
        volumes:
          - /root/.local/share/pnpm/store:copy-on-write # pnpm 存储缓存
      stages:
        - name: 安装前端依赖
          script: pnpm --dir ./cmd/frontend install --frozen-lockfile
        - name: 生成前端测试覆盖率
          # 覆盖范围为 cmd/backend/static/js（手写 JS），已排除 static/libs 下的第三方 htmx，
          # 具体配置见 cmd/frontend/vitest.config.mts
          script: "make cover-node"
        - name: 上报覆盖率（全量红线）
          type: testing:coverage
          options:
            lines: 80 # 全量红线(%)：当前基线约 97%，留余量后逐步上调
            key: node # 多报告数据键：与 Go 侧（key: go）区分，各自写入 meta map 互不覆盖
            name: Node Coverage # 徽章显示名，与 key 一对一对应
            pattern: "cmd/frontend/coverage/lcov.info"
            breakIfNoCoverage: true # 报告缺失直接失败，避免测试挂了却静默跳过
          exports:
            lines: NODE_COVERAGE_LINES
            diff_pct: NODE_COVERAGE_DIFF_PCT
        - name: 输出覆盖率
          script: 'echo "node coverage: lines=$NODE_COVERAGE_LINES diff=$NODE_COVERAGE_DIFF_PCT"'
  pull_request:
    # ...既有 PR 流水线保持不动...
    - runner:
        tags: cnb:arch:amd64
      docker:
        image: docker.cnb.cool/dtapp/golang
        volumes:
          - /root/.local/share/pnpm/store:copy-on-write
      stages:
        - name: 安装前端依赖
          script: pnpm --dir ./cmd/frontend install --frozen-lockfile
        - name: 生成前端测试覆盖率
          script: "make cover-node"
        - name: 上报覆盖率（增量红线）
          type: testing:coverage
          options:
            diffLines: 50 # 增量红线(%)：本 PR 变更代码的覆盖率，低于此值阻断
            lines: 80 # 全量底线与 push 一致，防总量被单 PR 拉低
            key: node
            name: Node Coverage
            pattern: "cmd/frontend/coverage/lcov.info"
            breakIfNoCoverage: true
          exports:
            lines: NODE_COVERAGE_LINES
            diff_pct: NODE_COVERAGE_DIFF_PCT
        - name: 输出覆盖率
          script: 'echo "node coverage: lines=$NODE_COVERAGE_LINES diff=$NODE_COVERAGE_DIFF_PCT"'
```

统一 CI 镜像需允许 pnpm 构建脚本（`pnpm config set ignore-scripts false`），`@parcel/watcher` 的构建脚本才可执行；`pnpm-workspace.yaml` 的 `allowBuilds` 主要服务本地开发。

## 关键决策（实现时遵循）

1. **happy-dom 而非 node**：被测代码是浏览器全局脚本，node 下加载即崩；代价是测试稍慢，可忽略。
2. **`root: '..'`**：覆盖率 glob 逃不出 vitest 的 root，这是跨目录源码的唯一解。
3. **全量度量**：`coverage.include` 显式列出 `backend/static/js/**/*.js`，未测试文件按 0% 计入分母，指标不虚高（Vitest 5 已移除 `coverage.all`，全量由 include 实现）。当前 4 个文件全有测试， 所以基线直接就是 97% 量级；若以后新增 `js/` 下文件而没写测试，总量会被拉低——这是预期行为。
4. **排除 `static/libs`**：第三方 htmx 不是本项目的代码，计入只会稀释指标（与 Go 侧排除 ent 同理）。
5. **不设 `lang`**：`lang=go` 仅 golang 格式报告需要；lcov 由插件自动识别。
6. **必须带 `key`/`name`**：与 Go 侧共存时，每份都要有唯一 `key`（`node`）与对应 `name`。 多个 key 各自写入 meta map 并生成独立徽章；省略 key 会被后一份报告覆盖，只剩最后一个徽章。
7. **红线棘轮**：`lines: 80` 贴当前基线下沿；`diffLines: 50`（变更代码过半覆盖）长期不动或逐步上调。
8. **两处 ignore 都要配**：`.gitignore` 管版本库，前端包级 `.prettierignore` 管 `pnpm lint`。
9. **YAML 细节**：script 含 `": "` 等特殊字符时整体用单引号包裹；独立并行流水线，勿并入既有 stages。

## 验收标准

- `pnpm --dir ./cmd/frontend test` 全绿；本地执行 `make cover-node` 产出 `cmd/frontend/coverage/lcov.info`， total 与预期一致（当前语句 97.61% / 分支 95.45% / 函数 100% / 行 97.43%）。
- `make check-node` 全通过（含新增的 `pnpm test` 步骤）。
- YAML 解析正确；push/pull_request 各新增一条独立流水线，与 Go 覆盖率流水线并行，覆盖率命令统一走 `make cover-node`（定义在 Makefile「测试覆盖率」节）。
- 首次推送后确认「Go Coverage」与「Node Coverage」两个徽章都生成，pattern 解析正常。
