# docs 目录上下文入口

本文档是 `docs/` 的局部 `AGENTS.md`，用于说明当前目录的职责边界、文档索引、阅读顺序与编辑规则。全仓通用规则、规则优先级与验证命令以根 [AGENTS.md](../AGENTS.md) 为准，本文件不重复。

## 1. 职责边界

`docs/` 承载 `ldgo-base` 的项目级 Knowledge 与 Specification，是根 `AGENTS.md` 显式索引的上下文入口（Explicit）。

- 负责：说明仓库架构、长期工程约定、必须遵守的规范，以及本地工具链与验证 playbook。
- 不负责：业务服务接入手册、临时调试记录、任务进度、生成产物，以及重复抄写源码即可获得的实现细节。

按仓库实际情况裁剪：`ldgo-base` 是内部 Go 基础库，没有面向用户的产品功能文档，因此不创建 `product/`；`ldgo-base` 没有在线服务部署与监控告警，`operations/` 仅承载本地工具链与验证 playbook。

## 2. 目录与文档索引

| 路径 | 类型 | 说明 |
| --- | --- | --- |
| `spec/error-handling.md` | Specification | `lderr` 错误归一化、错误码声明与错误判断规范 |
| `spec/logging.md` | Specification | `ldlog` / `ldctx` 结构化日志规范 |
| `spec/testing.md` | Specification | 单测、覆盖率、格式化与认知复杂度的验证约束 |
| `architecture/overview.md` | Knowledge | 仓库分层、包职责与跨包复用关系 |
| `foundations/engineering-conventions.md` | Specification | 长期生效的代码风格、注释与提交说明约定 |
| `operations/verification.md` | Knowledge | 本地工具链、验证命令与常见问题排查 |

新增、删除或重命名文档时，必须同步更新本索引与根 `AGENTS.md` 的上下文索引。

## 3. 阅读顺序（按任务取用）

先读根 `AGENTS.md` 与本文档，再按任务只读取对应文档：

| 任务 | 必读文档 |
| --- | --- |
| 新增或修改对外返回的错误、错误码 | `spec/error-handling.md` |
| 增加日志字段或调整日志输出 | `spec/logging.md` |
| 修改公共 API、新增包或重构依赖关系 | `architecture/overview.md`、`foundations/engineering-conventions.md`、`spec/testing.md` |
| 运行测试、覆盖率、格式化或认知复杂度检查 | `operations/verification.md` |
| 新增、迁移或拆分文档 | 本文档 |

## 4. 文档放置与编辑规则

- 类型判定：约束行为与正确性的内容放 `spec/`；解释系统结构与设计的内容放 `architecture/`；长期复用、跨功能生效的工程约定放 `foundations/`；环境、命令与排障 playbook 放 `operations/`。
- 文件命名：小写字母与连字符的 `kebab-case`，扩展名 `.md`，一文档一主题。
- 语言：正文使用中文；代码标识符、命令、原始报错、日志与必须保留的技术术语保持原文。
- 来源可追溯：行为与规则描述必须能在源码、测试、`makefile`、CI 配置或 `.ggt/config.yaml` 中找到依据；不确定的信息先核实，不写入推断。
- 代码引用优先给出路径与符号，避免大段复制源码；示例保持最小且与当前实现一致。
- 迁移或拆分文档时保留唯一入口，合并重复内容并更新本索引与根 `AGENTS.md` 索引，避免同义规范在多个位置产生冲突。
- 自查要求：变更后确认链接与路径有效、描述与当前实现一致、无失效示例与过期配置；被废弃内容应删除、迁移或显式标注 deprecated。
- 不写入临时任务进度、调试输出、凭证、密钥或个人信息。
