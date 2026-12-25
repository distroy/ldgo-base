# 测试与验证规范

本文件是 `ldgo-base` 测试与质量门禁相关的 Specification。具体命令与排障见 `docs/operations/verification.md`，阈值以 `.ggt/config.yaml` 与 CI 配置为准。

## 1. 硬性规则

1. 改动公共包行为或修复问题时，必须补充或更新对应的 `_test.go` 用例；单测应覆盖改动分支与边界情况。
2. 默认单测不依赖服务端、Redis 或外部网络资源；涉及 Redis 等外部依赖的测试在本地资源可用时运行，缺失时在结果中如实记录，不得伪造通过结果或通过跳过测试掩盖失败。
3. 提交前至少执行 `go test ./...` 与 `go build ./...`；涉及工具链与门禁时执行 `make go-test`、`make coverage`、`make format`、`make cognitive` 中相关项。
4. 本仓库 CI（`.github/workflows/go.yml`）在 Go 1.24.2 下执行三类门禁：
   - `git-diff-go-format`：格式化检查；
   - `git-diff-go-cognitive`：认知复杂度检查；
   - `make go-test` 后执行 `git-diff-go-coverage -file log/go-coverage.out`：单测与覆盖率检查。
5. 覆盖率检查规则来自 `.ggt/config.yaml`：当前为全量模式（`mode: all`）、阈值 `rate: 0.70`、Top 10 未覆盖文件，排除 `3rd/` 与 `*/example/*.go`。阈值或排除规则变更必须以配置文件为准，不在此文档另立口径。
6. 认知复杂度检查规则来自 `.ggt/config.yaml`：当前为全量模式、函数复杂度阈值 `over: 15`，排除 `3rd/`。
7. 验证结果必须如实报告：执行了哪些命令、哪些通过、哪些因外部条件未执行。

## 2. 测试命令

```bash
go test ./...
go build ./...

make go-test      # 运行全部单测并生成 log/go-coverage.out 与 go-coverage.html
make coverage     # 先执行 make go-test，再按 .ggt/config.yaml 检查覆盖率
make format       # go-format 格式化
make cognitive    # go-cognitive 认知复杂度检查
```

## 3. Few-shot

正例：为公共包新增行为补充同包单测，覆盖成功与失败分支。

```go
func TestParse(t *testing.T) {
	// 在 ldenv/parse_test.go 中覆盖解析成功、默认值与非法输入等场景
}
```

反例：因本地无外部依赖而伪造通过结论。

```text
// 反例：“Redis 测试未执行，但整体测试通过” 这类模糊结论
// 正确做法：明确记录 go test ./... 中因外部资源缺失未运行的用例与原因
```
