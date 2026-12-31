# 工程约定

本文件是 `ldgo-base` 长期生效的工程约定（Specification），补充根 `AGENTS.md` 中的通用规则；具体错误处理与日志规范见 `docs/spec/` 下对应文档。

## 1. 基础约束

- Go 版本 1.24+，module 路径固定为 `github.com/distroy/ldgo-base`，不要改动。
- 每个源文件顶部保留 `/* Copyright (C) distroy */` 版权头。
- 公共包使用 `ld*` 前缀，不对外暴露内部实现包。
- 仓库级共享内部实现位于 `internal/<name>_i0`，包名统一为 `package <name>_i0`，可被本仓库内的多个 `ld*` 包复用。
- 单个 `ldxx` 包的私有实现位于 `ldxx/internal/<name>_i1`，包名统一为 `package <name>_i1`，仅允许 `ldxx` 及其子树引用。
- 内部包目录名必须与 package name 一致，`_i0`、`_i1` 分别作为仓库级与包级的私有可见范围后缀，不再使用单独的 `_` 或 `__` 后缀。
- 不修改 `3rd/` 内第三方源码；不修改或提交 `ggt/` submodule 内部代码与指针变化。

## 2. 代码风格

- 遵循 Go 官方 `gofmt` 约定，并配合仓库 `go-format`（`make format`）统一格式化；提交前确保通过格式化检查。
- `import` 统一放在文件开头，按标准库、第三方、本仓库分组，避免非必要的局部导入。

```go
import (
	"context"
	"time"

	"github.com/distroy/ldgo-base/ldconv"
	"github.com/distroy/ldgo-base/ldlog"
)
```

- 魔法数优先提取为具名常量，放到文件顶部或对应包的 `constant.go` 中。
- 保持错误处理 fail-fast；配置或初始化失败不得静默吞错。
- 优先使用已有泛型与工具函数（如 `ldslice.Get`、`ldconv` 系列、`lditer`、`ldsync`），减少重复样板代码。
- 关键链路记录可定位的结构化信息（key、token、耗时、队列积压等），但不得泄露凭证。
- 新增或改动公共 API 时，确认是否引入不必要的参数、全局变量或全局函数；保持 API 面精简，收敛到单一对象或函数。

## 3. 注释规范

- 新增或实质修改的每个类型、函数和方法必须补充或更新中文 Docstring，说明职责、参数、返回值、异常、状态变化与副作用。
- 对外上报 / 对外暴露能力（如 metric、错误码、配置项）应在文件头 Docstring 中说明其 name、tag 与含义，使调用方无需读实现即可理解口径。
- 重要成员变量和状态标志应说明业务含义、生命周期、初始化与重置时机、并发归属，以及必须保持的不变量。
- 并发逻辑应说明 goroutine、锁、原子操作、channel 与取消之间的关系，解释执行顺序为何安全，以及关闭、取消或迟到回调如何处理。
- 注释必须与代码同步维护；修改实现时检查相邻 Docstring 与块注释，删除失效描述及大段被注释掉的旧实现，避免逐行复述代码或添加无实际信息的模板化注释。

## 4. 提交说明规范

- 提交标题使用 Conventional Commits 格式：`type(scope): summary`。`type` 根据变更性质选择 `feat`、`fix`、`refactor`、`perf`、`docs`、`test`、`build` 或 `chore`；`scope` 使用变更所在包名（如 `ldenv`、`ldlog`、`ldtime`）。
- `summary` 默认使用简洁英文和祈使语气，直接说明可观察的行为变化，例如 `feat(ldenv): support time.Duration & time.Time`、`fix(ldtime): fix yaml unmarshal Duration`；禁止使用 `update`、`misc`、`changes` 等无法表达修改目的的笼统描述。
- 纯重命名、小型文档修正等简单变更可以只写标题；涉及行为、并发、兼容性或多个文件的非简单变更必须补充正文。
- 正文优先使用中文，先说明原有问题或修改背景，再说明核心实现和行为结果；存在默认值、兼容策略、回退路径、风险或限制时必须明确写出。
- 正文末尾记录实际执行的验证命令及结果；未执行的测试必须如实说明原因，不得把静态检查、推断或未运行的命令描述为测试通过。
- 每个提交保持单一目的；提交前检查暂存区差异，不混入无关格式化、生成文件、调试产物或开发人员已有的其他修改。

## 5. 详细规范指引

- 错误归一化与错误码声明：`docs/spec/error-handling.md`
- 结构化日志与上下文透传：`docs/spec/logging.md`
- 单测、覆盖率与质量门禁：`docs/spec/testing.md`
- 工具链命令与排障：`docs/operations/verification.md`
