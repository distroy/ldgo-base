# Agent 开发指南

本文档是 `ldgo-base` 仓库的根 `AGENTS.md`，即面向 Agent 的仓库级显式上下文入口（RepoLocal / Explicit），用于指导在 `ldgo-base` 仓库中的代码阅读、修改和验证。它只负责三件事：说明读取顺序与规则优先级、指引 Agent 找到相关上下文、保留少量全仓必须遵守的通用规则。

## 上下文入口与读取规则

### 读取顺序（渐进式披露）

1. 先读本文件，获取读取顺序、规则优先级、目录边界与全仓硬规则。
2. 进入目标子目录前，检查该目录及上级路径是否存在局部 `AGENTS.md`；存在时优先读取局部规则（当前已有 `docs/AGENTS.md`，后续在 `ld*` 包、`internal/*_i0` 或 `ld*/internal/*_i1` 新增局部入口时需同步更新下方索引）。
3. 按任务只读取相关上下文：目标 `ld*` 包、`internal/*_i0` 或 `ld*/internal/*_i1` 的源码与 `_test.go`，需要构建或验证时再读 `makefile`、`.github/workflows/go.yml`；需要规范或架构说明时按 `docs/AGENTS.md` 索引读取。
4. 默认不一次性加载无关包或长文档；仅在需要时通过定向检索（`Grep`、`Glob`、`rg`）按需读取。

### 上下文索引

| 路径 | 类型 | 说明 |
| --- | --- | --- |
| `AGENTS.md` | Specification | 根级上下文入口，全仓通用规则与索引 |
| `makefile`、`.github/workflows/go.yml` | Knowledge | 构建、格式化、认知复杂度与测试的显式入口 |
| `go.mod`、`go.sum` | Knowledge | module 路径、Go 版本与依赖声明 |
| `ld*/`、`internal/*_i0/`、`ld*/internal/*_i1/` | Artifact | 公共包、仓库级内部实现与包内私有实现，具体行为以源码和测试为准 |
| `3rd/`、`ggt/` | Artifact | 内嵌第三方代码与 git 子模块，默认不改动 |
| `.ggt/config.yaml` | Knowledge | `ggt` 工具链配置，含单测覆盖率、认知复杂度、格式化规则与阈值 |
| `docs/` | Context | 项目文档目录，局部入口见 `docs/AGENTS.md`，包含 spec、architecture、foundations、operations |
| `README.md`、`ld*/AGENTS.md`、`internal/*_i0/AGENTS.md`、`ld*/internal/*_i1/AGENTS.md` | Context | 当前不存在；如后续新增需在本索引登记 |

### docs/ 目录说明

`docs/` 用于承载项目级 Knowledge 与 Specification，按以下职责组织；新增文档时按此放置并在上方上下文索引及 `docs/AGENTS.md` 中登记：

| 路径 | 类型 | 说明 |
| --- | --- | --- |
| `docs/AGENTS.md` | Context | `docs/` 的局部上下文入口，说明文档放置、编辑、迁移、自查与阅读规则 |
| `docs/spec/` | Specification | 影响代码正确性、工程一致性、跨模块协作与评审判断的规范性上下文，当前包含错误处理、日志、测试规范 |
| `docs/product/` | Knowledge | 当前不创建：`ldgo-base` 是内部基础库，没有面向用户的产品功能文档 |
| `docs/architecture/` | Knowledge | 系统架构、模块边界、核心设计与技术决策等架构文档 |
| `docs/foundations/` | Specification | 长期生效、跨功能复用的项目级工程约定与基础知识 |
| `docs/operations/` | Knowledge | 本地工具链、验证命令与排障 playbook（如后续有发布、回滚、环境、监控告警内容继续放此目录） |

### 规则优先级

规则冲突时按「类型 → 作用域 → 发现方式」的顺序解决：

1. Specification > Knowledge
2. RepoLocal > OrgShared > GlobalPortable
3. Explicit > Implicit

例如：OrgShared Specification 优先于 RepoLocal Knowledge；RepoLocal Specification 优先于 OrgShared Specification。无法确认来源或语义时，先做只读核实；仍无法确认则向开发人员说明不确定点并等待确认。

### 上下文分类与承载形式

- 按类型：Specification 是约束行为与正确性的规范性上下文（本文件第 3、5、6、8 节，以及 `makefile`、`.github/workflows/go.yml` 中的强制校验）；Knowledge 是帮助理解系统的描述性上下文（仓库定位、分层架构、复用关系、源码与测试）。
- 按作用域：本文件属于 RepoLocal；AIP Coding Harness 等团队级工程规范属于 OrgShared；可对外公开的通用实践属于 GlobalPortable。
- 按发现方式：本文件、`makefile`、CI 配置与源码注释属于 Explicit，可从根入口或目录结构自然发现；未登记的 Skill、Rules、个人配置属于 Implicit，不能作为 Agent 必须遵守的唯一依据。
- 承载要求：Specification 优先使用 Explicit 形式（本文件或 `docs/spec/`）；需要跨项目共享的 Knowledge 可考虑 Skill 或 Rules 形式。规则本质上仍是上下文，必须强制阻断的部分交给 CI、lint、test、hook、review gate 等确定性机制。

### 局部 AGENTS.md 约定

当某个 `ld*` 包、`internal/*_i0` 目录或 `ld*/internal/*_i1` 目录的规则复杂到需要局部说明时，可在该目录新增 `AGENTS.md`，内容只包括：

1. 当前目录的职责边界与不负责的范围；
2. 本目录的构建、测试命令与注意事项；
3. 本目录相关 Knowledge / Specification 的索引；
4. 少量目录特有规则，以及向更深层目录继续阅读的入口。

局部 `AGENTS.md` 不得复制全仓通用规则（全仓规则以本文件为准），也不承载与当前目录无关的业务设计或操作手册。新增或删除局部 `AGENTS.md` 后，必须同步更新本文件的读取顺序说明与上下文索引。

### 本文件的内容边界

本文件只保留上下文索引与少量全仓必须遵守的通用规则，不应写入大段业务设计、字段表、平台接入细节或长篇操作手册。这类内容应放入 `docs/`（目录职责见上方「docs/ 目录说明」），或以源码、测试为准，并在上方上下文索引中登记入口。统一语义与发现方式，不强制所有目录机械复制同一棵目录树。

### 构建原则

- **不要修复结果，修复过程**：同类问题优先补充可复用的上下文、规范入口、稳定流程或可执行验证命令，而非只修正某一次产出。
- **Context Not Control**：本文件提供的是上下文约束，不保证 Agent 一定严格执行；需要强制阻断的规则交给确定性机制（CI、lint、test、git hook、review gate），即 `.github/workflows/go.yml` 与 `makefile` 中的校验 target。
- **渐进式披露**：本文件只保留上下文索引与少量全仓硬规则，具体包实现细节通过源码、测试与局部文档获取。
- **善用 Few-shot**：高歧义、高风险、易误用的约定应提供正例、反例与边界例；更新规范时优先引用仓库内已有正例，及时删除、迁移或标注已过时的规则与错误示例，避免坏模式被重复模仿。

## 沟通语言

- 模型与开发人员的沟通、方案说明、验证结果和交付说明必须使用中文。
- 代码标识符、命令、原始报错、日志和必须保留的技术术语不强制翻译，以保证准确性和可执行性。

## 1. 仓库定位

这是一个内部 Go 基础库（module `github.com/distroy/ldgo-base`，Go 1.24+），提供通用工具能力，供上层业务服务复用。它不是一个可运行的服务，没有启动入口；核心交付物是若干相对独立的 `ld*` 工具包。

主要目录：

- `ld*` 顶层包：对外暴露的公共工具包，例如 `ldconv`（类型转换）、`lderr`（统一错误码）、`ldlog`（结构化日志）、`ldctx`（context 与日志桥接）、`ldtime`（时间 / `Duration` 类型）、`ldenv`（环境变量解析）、`ldflag`（命令行 flag）、`ldtags`（struct tag 解析）、`ldredis`（Redis 封装）、`ldrate`（限流）、`ldmetric`（指标）等。
- `internal/`：仓库级内部实现，目录名与包名统一使用 `_i0` 后缀（如 `time_i0`、`ctx_i0`、`cmp_i0`、`buf_i0`、`race_i0`、`jsontag_i0`），供仓库内多个 `ld*` 包共享，不对仓库外暴露。
- `ld*/internal/`：单个 `ld*` 包的私有实现，目录名与包名统一使用 `_i1` 后缀（如 `ldlog/internal/handler_i1`、`ldref/internal/struct1_i1`），仅允许所属 `ld*` 包及其子树引用。
- `3rd/`：本地内嵌的第三方代码（`yaml`、`decimal`、`convey`、`gomonkey`），保持原样，不对外修改。
- `ggt/`：Git submodule（`github.com/distroy/git-go-tool`），提供 git hook 与 `go-format` / `go-cognitive` 等工具。
- `makefile`、`go.mod`、`go.sum`：构建与依赖声明。

修改前先确认目标文件属于根仓库、`internal/`、`3rd/` 还是 submodule。除非任务明确要求，否则不要修改 `3rd/` 内的第三方代码，也不要修改或提交 `ggt/` submodule 内部代码与指针变化。

## 2. 核心架构

本仓库没有单一业务调用链，架构核心是「公共能力下沉到 `ld*` 包、共享底层实现收敛到 `internal/*_i0` 包、单包私有实现收敛到 `ld*/internal/*_i1` 包」的分层约定：

- `internal/*_i0` 是仓库级底层原语（时间解析、context 封装、比较与 buffer 等），不依赖业务，供多个 `ld*` 包共享。
- `ld*/internal/*_i1` 是单个 `ld*` 包的私有实现，仅在所属包内部复用；其依赖方向可以是 `ldxx` 公共包 → `ldxx/internal/*_i1` → `internal/*_i0`。
- `ld*` 公共包在 `internal/*_i0` 与彼此之上构建；跨包复用应优先使用已有 `ld*` 能力，而不是重新实现。
- 典型复用关系示例：`ldenv` 的类型转换复用 `ldconv`、tag 解析复用 `ldtags`、字符串命名转换复用 `ldstr`、时间解析复用 `internal/time_i0`；`ldredis` 的日志走 `ldctx.LogD/E/W` + `ldlog` 字段，错误走 `lderr`。

关键公共能力约定：

- 类型转换统一复用 `ldconv`（如 `ToInt64`、`ToBool`、`ToFloat64`、`ToBytes`、`ToJsonNumber`），新增类型支持时不要另写解析逻辑。
- 错误统一走 `lderr`：底层错误用 `lderr.Wrap(err, lderr.ErrXxx)` 归一化，对外返回单一错误码；不要在公共 API 上直接暴露传输层 / 协议层的原始错误。
- 日志统一走 `ldlog`（结构化 `Attr` 字段）与 `ldctx` 的 `LogD/LogI/LogW/LogE` 系列方法，保持全链路关键信息可关联。

新增能力时先确认是否已有对应的 `ld*` 包可复用，再决定是否新增包。不要引入隐式全局状态，公共工具应保持无业务耦合。

## 3. 不可破坏的约束

- 目标 Go 版本为 1.24+，module 路径固定为 `github.com/distroy/ldgo-base`，不要改动。
- 每个源文件顶部保留 `/* Copyright (C) distroy */` 版权头。
- 包命名遵循既有约定：公共包使用 `ld*` 前缀，仓库级内部包使用 `internal/*_i0` 且包名为 `package *_i0`，包内私有包使用 `ld*/internal/*_i1` 且包名为 `package *_i1`。目录名必须与 package name 一致。
- 类型转换、时间 / Duration 解析、错误码、日志等通用能力必须复用已有 `ld*` 与 `internal/*_i0` 实现，不重复造轮子。
- 对外公共函数只抛出 `lderr` 体系内归一化后的错误；新增错误码应在 `lderr/errors.go` 中按既有分区与编号规范声明。
- 时间相关常量（如 `internal/time_i0` 中的 `TimeLayout`、`DateLayout`）与 Duration 解析口径保持不变，改动前确认所有依赖方。
- 不修改 `3rd/` 内第三方源码；不修改或提交 `ggt/` submodule 内部代码与指针变化。

## 4. 构建、依赖与工具链

本仓库通过 `makefile` 提供统一入口，常用 target：

- `make go-test`：运行 `go test ./...` 并生成覆盖率报告（输出到 `log/go-coverage.*`）。
- `make coverage`：先运行 `make go-test`，再调用 `git-diff-go-coverage` 按 `.ggt/config.yaml` 的阈值与排除规则检查单测覆盖率。
- `make format`：调用 `go-format` 做统一格式化。
- `make cognitive`：调用 `go-cognitive` 做认知复杂度检查。
- `make dep`：`go mod tidy`，整理依赖。
- `make setup`：初始化 submodule、安装 git hook 与 `git-go-tool` 相关命令（首次使用或工具缺失时执行）。

直接等价命令：

```bash
go test ./...
go build ./...
```

运行测试前无需连接任何服务端、Redis 或外部资源；涉及 Redis 等外部依赖的测试应在本地可用时运行，缺失时如实记录而非伪造通过结果。

## 5. 方案确认机制

所有涉及代码、配置、脚本、测试或文档的修改任务，都必须遵循「先确认方案，后执行修改」的协作流程：

1. 在修改任何文件前，先完成必要的只读调研，并向开发人员说明需求理解、影响范围和现状判断。
2. 提供可执行的修改方案；存在多种合理实现时，应列出主要备选方案，说明各自的优缺点、兼容性、风险和验证方式，并明确给出推荐方案及推荐理由。
3. 等待开发人员完成方案选择并明确确认。只有收到「确认」「按该方案执行」「开始修改」等清晰授权后，才能进行实际的文件修改、格式化、依赖变更或其他会改变工作区状态的操作。
4. 开发人员确认后，严格按选定方案实施。若执行过程中发现前提不成立、影响范围明显扩大或需要改变关键设计，应暂停修改，补充说明并再次请求确认。
5. 未获得明确确认时，只允许进行只读分析、代码检索、方案设计和问题澄清，不得以默认假设代替开发人员做最终选择。
6. 对接口或配置来源、文件位置、业务语义、历史兼容原因等任何不确定事项，必须先检索权威依据；仍无法确认时，必须向开发人员说明不确定点并等待确认后再修改。不得凭空捏造来源、行为、字段定义或实现细节。

若开发人员在任务描述中已经明确指定实现方案并直接要求执行，可视为已完成该方案的确认；但仍需在修改前简要复述实施范围及主要风险。

## 6. 修改流程

1. 先用 `rg` 或代码检索定位目标符号的调用方、类型定义、测试与相关文档。
2. 阅读目标模块及其直接依赖，确认包边界、并发 / 生命周期与公共 API 面。
3. 优先复用现有 `ld*`、`internal/*_i0` 与 `ld*/internal/*_i1` 能力，不重复实现类型转换、时间、错误码或日志逻辑。
4. 新增或改动公共 API 时，确认是否引入不必要的参数、全局变量或全局函数；保持 API 面精简，收敛到单一对象或函数。
5. 修改后检查 `git diff`，确认没有误改 `3rd/`、`ggt/`、生成文件或无关格式化。
6. 反向检查 Context：若新增、删除或重命名顶层包、文档入口或公共约定，同步更新本文件的上下文索引；确认 Docstring、注释与实现一致，删除失效描述与过时示例。
7. 在提交前执行相关测试与编译检查，并在结果中说明未执行的验证。

### 代码风格

- 遵循 Go 官方 `gofmt` 约定，并配合仓库 `go-format`（`make format`）做统一格式化；提交前确保通过格式化检查。
- `import` 统一放在文件开头，按标准库、第三方、本仓库分组；避免非必要的局部导入。
- 魔法数优先提取为具名常量，放到文件顶部或对应的 `constant.go` 中。
- 保持错误处理 fail-fast；配置或初始化失败时不要静默吞错。
- 优先使用已有泛型与工具函数（如 `ldslice.Get`、`ldconv` 系列），减少重复样板代码。
- 关键链路记录可定位的结构化信息（key、token、耗时、队列积压等），但不得泄露凭证。

### 注释规范

- AI 新增或实质修改的每个类型、函数和方法都必须补充或更新中文 Docstring，说明职责、参数、返回值、异常、状态变化与副作用。
- 对外上报 / 对外暴露能力（如 metric、错误码、配置项）应在文件头 Docstring 中说明其 name、tag 与含义，使调用方无需读实现即可理解口径。
- 重要成员变量和状态标志应说明业务含义、生命周期、初始化与重置时机、并发归属，以及必须保持的不变量。
- 并发逻辑应说明 goroutine、锁、原子操作、channel 与取消之间的关系，并解释执行顺序为何安全，以及关闭、取消或迟到回调如何处理。
- 注释必须与代码同步维护。修改实现时应检查相邻 Docstring 和块注释，删除失效描述及大段被注释掉的旧实现，避免逐行复述代码或添加无实际信息的模板化注释。

## 7. 验证命令

仓库级测试与编译：

```bash
go test ./...
go build ./...
```

生成覆盖率报告（输出到 `log/`）：

```bash
make go-test
```

检查单测覆盖率（先执行 `make go-test`，阈值与排除规则见 `.ggt/config.yaml`）：

```bash
make coverage
```

格式化与认知复杂度检查：

```bash
make format
make cognitive
```

若本地缺少平台依赖，优先运行不需要服务端或外部资源的单元测试，并明确记录依赖缺失，而不是伪造通过结果。

## 8. Git 和文件边界

- 保留用户已有的工作区修改，不使用 `git reset --hard` 或 `git checkout --` 覆盖文件。
- 不提交 `*.vim`、`*.log`、`log/`、`*.bak`、`example/` 等已在 `.gitignore` 忽略的产物。
- 不修改 `3rd/` 内第三方代码；不修改或提交 `ggt/` submodule 内部代码与指针变化。
- 完成任务时报告：修改文件、行为变化、验证命令及测试结果。

### 提交说明规范

- 提交标题使用 Conventional Commits 格式：`type(scope): summary`。`type` 根据变更性质选择 `feat`、`fix`、`refactor`、`perf`、`docs`、`test`、`build` 或 `chore`；`scope` 使用变更所在包名（如 `ldenv`、`ldlog`、`ldtime`）。
- `summary` 默认使用简洁英文和祈使语气，直接说明可观察的行为变化，例如 `feat(ldenv): support time.Duration & time.Time`、`fix(ldtime): fix yaml unmarshal Duration`；禁止使用 `update`、`misc`、`changes` 等无法表达修改目的的笼统描述。
- 纯重命名、小型文档修正等简单变更可以只写标题。涉及行为、并发、兼容性或多个文件的非简单变更必须补充正文。
- 正文优先使用中文，先说明原有问题或修改背景，再说明核心实现和行为结果；存在默认值、兼容策略、回退路径、风险或限制时必须明确写出。
- 正文末尾记录实际执行的验证命令及结果；未执行的测试必须如实说明原因，不得把静态检查、推断或未运行的命令描述为测试通过。
- 每个提交保持单一目的。提交前检查暂存区差异，不混入无关格式化、生成文件、调试产物或开发人员已有的其他修改。
