# 本地工具链与验证 Playbook

本文件是 `ldgo-base` 的操作类 Knowledge，说明本地构建、测试、覆盖率与质量检查命令及常见问题排查。规范约束见 `docs/spec/testing.md`。

## 1. 环境准备

- Go 1.24+（CI 使用 Go 1.24.2）。
- 首次使用或工具缺失时执行：

```bash
make setup
```

`make setup` 会完成：

1. `git submodule init` 与 `git submodule update`；
2. 设置 `git config core.hooksPath "ggt/git-hook"`；
3. 安装 `git-diff-go-cognitive`、`git-diff-go-coverage`、`git-diff-go-format`、`go-cognitive`、`go-format`。

## 2. 常用命令

| 命令 | 作用 | 产物 / 说明 |
| --- | --- | --- |
| `go build ./...` | 编译全部包 | 无产物，用于编译检查 |
| `go test ./...` | 运行全部单测 | 不生成覆盖率文件 |
| `make go-test` | 运行全部单测并生成覆盖率报告 | `log/go-coverage.out`、`log/go-coverage.html` |
| `make go-test-report` | 同 `go-test`，并输出 JSON 报告 | 额外生成 `log/go-test.json` |
| `make coverage` | 先执行 `make go-test`，再检查覆盖率 | 按 `.ggt/config.yaml` 阈值与排除规则判定 |
| `make format` | 调用 `go-format` 统一格式化 | 依赖 `make setup` |
| `make cognitive` | 调用 `go-cognitive` 检查认知复杂度 | 依赖 `make setup` |
| `make dep` | 执行 `go mod tidy` | 整理依赖 |

`log/` 已在 `.gitignore` 中忽略，覆盖率与测试报告不要提交。

## 3. 配置与 CI 门禁

`.ggt/config.yaml` 是 `ggt` 工具链配置来源，当前主要规则：

- `go-coverage`：全量检查（`mode: all`），阈值 `rate: 0.70`，展示 Top 10 未覆盖文件，排除 `3rd/` 与 `.*/example/[^/]+\.go$`。
- `go-cognitive`：全量检查，函数复杂度阈值 `over: 15`，排除 `3rd/`。
- `go-format`：全量检查，排除 `3rd/`，关闭 package 命名检查，函数参数数量限制为 5。

`.github/workflows/go.yml` 在 push / pull_request 时执行：

- `go-format-job`：`make setup` 后运行 `git-diff-go-format`；
- `go-cognitive-job`：`make setup` 后运行 `git-diff-go-cognitive`；
- `go-test-job`：`go mod download`、`make setup`、`make go-test`，最后运行 `git-diff-go-coverage -file log/go-coverage.out`。

## 4. 常见问题排查

| 现象 | 排查与处理 |
| --- | --- |
| `git-diff-go-coverage: command not found` 或同类工具缺失 | 执行 `make setup` 安装 `git-go-tool` 相关命令 |
| `make coverage` 报覆盖率不达标 | 打开 `log/go-coverage.html` 查看未覆盖行；命令输出会列出 Top 未覆盖文件与行号，补充对应单测后重跑 |
| 格式化或认知复杂度检查失败 | 分别执行 `make format`、`make cognitive` 修复后重跑；提交前重新执行相关检查 |
| Redis 等外部依赖相关测试无法运行 | 默认单测不应依赖外部资源；本地无外部服务时先运行不依赖外部资源的测试，并在结果中如实记录未执行原因 |
| `make setup` 网络受限导致工具安装失败 | 检查本机 Go 模块代理与网络；已安装工具可先通过 `which <tool>` 确认，仍无法安装时如实记录阻塞点 |

## 5. 提交前检查清单

1. `go build ./...` 通过；
2. `go test ./...`（或 `make go-test`）通过，外部依赖缺失导致的未执行项已如实记录；
3. `make coverage` 通过，或确认本次改动未引入新的未覆盖代码；
4. `make format`、`make cognitive` 通过（涉及对应范围时）；
5. `git diff` 未混入 `3rd/`、`ggt/`、生成文件或无关格式化。
