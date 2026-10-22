# Go 单元测试覆盖率实现文案（可复制到其他项目交给 AI 实现）

> 来源：CertFlow 项目实战方案（CNB 云原生构建 + testing:coverage 内置任务）。

## 本项目落地情况（ikuai）

- 红线：push `lines: 20`；PR `diffLines: 50` + `lines: 20`。
- 多报告：`key: go` / `name: Go Coverage`，与前端 `key: node` 共存，各自生成独立徽章。
- 覆盖率产物：仓库根 `coverage.out`、`coverage.html`，已由 `.gitignore` 忽略。
- Makefile **不含**覆盖率目标：覆盖率命令直接内联在 `.cnb/workflows/push.yml` 与 `pull.yml`
  的「生成测试覆盖率」stage 中（覆盖率是纯 CI 门禁关注点，本地几乎不手动跑，
  放进 `make` 只会多一处要同步维护的地方）。命令原文见下方第 2 步。
- `make check-backend` 只跑 lint，不跑覆盖率，也不跑测试。

### ⚠️ 当前状态：Go 覆盖率流水线在 CI 中无法生效

测试文件**全部被 gitignore**，未提交到版本库：

```gitignore
# 后端相关
*_test.go
/tests
```

本地有 12 个测试文件共 548 行，但 `git ls-files "*_test.go"` 结果为 0。
原因是测试里写死了凭据和真实域名，例如
`internal/helper/ikuai/client_test.go` 中的：

```go
"https://asw-ikuai.dtapp.net/",
"asw",
"MTkwODhhNWUtZGE2My00ODRmLTg1ZDct",   // 硬编码 token
```

因此 CI 全新克隆后 `go test ./internal/...` 对每个包都报 `no test files`，
产不出 `coverage.out`，而 `breakIfNoCoverage: true` 会让流水线 3 **直接失败**。

在测试可提交之前，Go 覆盖率实际上处于「配置就绪但无数据」状态。
三个可选方向（需决策，本文档不代为选择）：

1. **测试改造后提交**：把凭据改为从环境变量读取（如 `os.Getenv("IKUAI_TOKEN")`），
   CI 侧用 CNB 的 secret 注入；这是唯一能让覆盖率真正产生数据的路。
2. **暂时摘掉 Go 覆盖率流水线**：等测试可提交再加回，避免流水线长期红灯。
3. **保留但放宽**：把 `breakIfNoCoverage` 改为 `false`，让流水线不报错、徽章显示空值——
   只是把失败藏起来，不推荐。

# 任务：为 Go 项目实现单元测试覆盖率上报与红线门禁（CNB 云原生构建）

## 背景与目标

- 构建平台是 CNB（cnb.cool），流水线配置在仓库根的 `.cnb.yml`（或 `.cnb/workflows/*.yml`，由 .cnb.yml include）。
- 使用 CNB 内置任务 `type: testing:coverage` 上报覆盖率：push 事件上报全量覆盖率并设红线，pull_request 事件额外计算增量覆盖率并设红线（diffLines 仅 PR 类事件生效）。
- 红线采用「棘轮策略」：初始值贴着当前基线往下留余量，防止误伤，后续随覆盖率提升逐步上调。

## 实现步骤

### 第 1 步：先测量当前覆盖率基线（定红线前必须做）

在本地运行并记录 total 覆盖率（按需调整测试范围）：

```bash
go test -coverprofile=/tmp/cov.out ./internal/... && go tool cover -func=/tmp/cov.out | tail -1
```

> 本项目当前实测 total 为 **3.6%**（且部分测试因直连外部服务而失败）。
> 注意：本地能跑出数字，但 CI 里没有任何测试文件（见上方「当前状态」），
> 所以本地数字**不代表** CI 能拿到的数字。

### 第 2 步：把覆盖率命令写进 CI（不建 Makefile 目标）

覆盖率是纯 CI 门禁关注点，本地几乎不手动跑，因此**不增加 `make coverage` 目标**，
命令直接内联在流水线的「生成测试覆盖率」stage 中。命令原文：

```bash
go test \
  -coverpkg=$(go list ./internal/... | grep -v '/internal/ent' | paste -sd, -) \
  -coverprofile=coverage.out ./internal/...
go tool cover -func=coverage.out
```

要点说明（这些注释应保留在 CI 的 stage 里，而不是只存在于文档中）：

- **不加 `-vet=off`**：本项目全仓未使用 i18n（`grep -rn i18n --include="*.go"` 无结果），
  `go vet ./internal/helper/ikuai/` 实测 `exit=0`，没有需要规避的 vet 报错。
  （该参数是从其他项目照搬的，本项目不适用。）
- `-coverpkg` 排除 ent 生成代码：实测 ent 占总语句数 **94.6%**
  （全部 225,382 条中 ent 占 213,232 条），计入会把指标压到接近 0，与排除 vendor 同理。
  测量方式：分别用含/不含 ent 的 `-coverpkg` 生成 profile，按 profile 第二列累加语句数。
- `go list ./internal/... | grep -v ... | paste -sd, -`：动态生成排除后的包清单，避免硬编码。
- 测试范围取 `./internal/...` 而非 `./...`：本仓库业务代码全部在 `internal/` 下，
  `cmd/` 仅是可执行入口，无需计入分母。
- YAML 里这条命令要用**单引号**包裹：其中的 `$(...)`、`|`、`"` 在普通标量里会被 YAML 解析器挑刺。

### 第 3 步：.gitignore 增加

```
coverage.out
coverage.html
```

### 第 4 步：流水线配置（push 与 pull_request 各用独立并行流水线，不并入既有 CI）

CNB 语义：事件键（如 `'**'`）下的值是 **Pipeline 数组，同事件多个数组条目 = 多条流水线并行执行**（并入同一个 pipeline 的 stages 会变串行，不要这样做）。

`.cnb.yml`（或 workflows 文件）中新增：

```yaml
"**":
  push:
    # ...既有流水线保持不动...
    # 新增：测试覆盖率流水线（与既有流水线并行）
    - runner:
        tags: cnb:arch:amd64
      docker:
        build: .cnb/Dockerfile # 复用项目构建环境
        volumes:
          - /root/.cache/go-build:copy-on-write # Go 构建缓存
          - /go/pkg/mod:copy-on-write # Go 模块缓存
      stages:
        - name: 生成测试覆盖率
          script:
            - go mod download
            # -coverpkg 排除 internal/ent：ent 生成代码占总语句数 94.6%（实测 225382 条中占 213232 条）
            # 测试范围取 ./internal/...（业务代码全在 internal/ 下，cmd/ 仅是可执行入口）
            # 不加 -vet=off：项目未使用 i18n，go vet 实测 exit=0
            - 'go test -coverpkg=$(go list ./internal/... | grep -v "/internal/ent" | paste -sd, -) -coverprofile=coverage.out ./internal/...'
            - go tool cover -func=coverage.out
        - name: 上报覆盖率（全量红线）
          type: testing:coverage
          options:
            lines: 20 # 全量红线(%)：低于此值阻断流水线。初始值=当前基线-5~7个百分点
            lang: go # golang 格式报告必须指定，否则计算有误差
            key: go # 多报告数据键：与 Node 侧（key: node）区分，各自写入 meta map 互不覆盖
            name: Go Coverage # 徽章显示名，与 key 一对一对应
            pattern: "coverage.out"
            breakIfNoCoverage: true # 报告缺失直接失败，避免测试挂了却静默跳过
          exports:
            lines: COVERAGE_LINES
            diff_pct: COVERAGE_DIFF_PCT
        - name: 输出覆盖率
          script: 'echo "coverage: lines=$COVERAGE_LINES diff=$COVERAGE_DIFF_PCT"'
  pull_request:
    # ...既有 PR 流水线保持不动...
    - runner:
        tags: cnb:arch:amd64
      docker:
        build: .cnb/Dockerfile
        volumes:
          - /root/.cache/go-build:copy-on-write
          - /go/pkg/mod:copy-on-write
      stages:
        - name: 生成测试覆盖率
          script:
            - go mod download
            - 'go test -coverpkg=$(go list ./internal/... | grep -v "/internal/ent" | paste -sd, -) -coverprofile=coverage.out ./internal/...'
            - go tool cover -func=coverage.out
        - name: 上报覆盖率（增量红线）
          type: testing:coverage
          options:
            diffLines: 50 # 增量红线(%)：本 PR 变更代码的覆盖率，低于此值阻断
            lines: 20 # 全量底线与 push 一致，防总量被单 PR 拉低
            lang: go
            key: go # 多报告数据键：与 Node 侧（key: node）区分，各自写入 meta map 互不覆盖
            name: Go Coverage # 徽章显示名，与 key 一对一对应
            pattern: "coverage.out"
            breakIfNoCoverage: true
          exports:
            lines: COVERAGE_LINES
            diff_pct: COVERAGE_DIFF_PCT
        - name: 输出覆盖率
          script: 'echo "coverage: lines=$COVERAGE_LINES diff=$COVERAGE_DIFF_PCT"'
```

## 关键决策（实现时遵循，有冲突按项目实际调整并说明）

1. **排除生成代码**：ent/mock/protobuf 等生成目录必须排除，否则指标被稀释到失去意义。
2. **红线初始值 = 当前基线减去 5~7 个百分点**，防止新增少量未覆盖代码就误触红线；每季度上调一次（棘轮）。
3. **PR 用 diffLines 管增量**：新代码必须过半覆盖，这是长期提升覆盖率的主要驱动力。
4. **breakIfNoCoverage: true**：防止测试编译失败时覆盖率阶段静默通过造成假绿。
5. **独立并行流水线**：与既有 CI 并行，互不阻塞；不要合并进既有 pipeline 的 stages（会串行）。
6. **YAML 细节**：script 值含 `": "` 等特殊字符时整体用单引号包裹；`go mod download` 前置覆盖冷缓存场景。
7. **多报告用 `key` 区分**：同一仓库若同时上报多份覆盖率（如 Go + Node），每份 `testing:coverage` 都必须带唯一 `key`（如 `go` / `node`）与对应 `name`。多个 key 会各自写入 meta map 并生成独立徽章；若省略 key，后一份报告会覆盖前一份，只能看到最后一个徽章。

## 验收标准

- 本地执行第 2 步的命令能跑通，产出 coverage.out，`go tool cover -func` 有 total 且与第 1 步基线一致（排除生成代码后）。
- YAML 解析正确；push/pull_request 各新增一条独立流水线，命令已内联（不再依赖 `make coverage`）。
- 首次推送后确认：仓库「洞察 → 单元测试覆盖率」徽章生成，红线数值符合预期。
- 注意：若测试里有依赖外部服务的集成测试（如 smartdns 直连 `asw-sd.dtapp.net`），
  网络抖动会让「生成测试覆盖率」stage 失败，属既有问题，与覆盖率配置无关。
