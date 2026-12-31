# 架构总览

本文件是 `ldgo-base` 的架构 Knowledge 文档，帮助理解仓库分层、包职责与跨包复用关系；具体行为以源码与测试为准。

## 1. 仓库定位

- 内部 Go 基础库，module 路径为 `github.com/distroy/ldgo-base`，目标 Go 1.24+。
- 不是可运行的服务，没有启动入口；核心交付物是若干相对独立的 `ld*` 工具包。
- 服务端只需引用对应 `ld*` 包，不依赖 `internal/*_i0`、`ld*/internal/*_i1` 与 `3rd/`。

## 2. 分层结构

```text
上层业务服务
  └── ld* 公共包（对外 API）
        ├── ld*/internal/*_i1 包内私有实现
        └── internal/*_i0 底层原语（仓库内部共享）
3rd/ 内嵌第三方代码（yaml、decimal、convey、gomonkey，保持原样）
ggt/ Git submodule 工具链（go-format、go-cognitive、git-diff-go-* 等）
```

- `internal/*_i0` 是仓库级底层原语，不依赖业务，供多个 `ld*` 包共享，不对仓库外暴露。
- `ld*/internal/*_i1` 是单个 `ld*` 包的私有实现，仅允许所属包及其子树引用。
- 依赖方向保持为 `ldxx` 公共包 → `ldxx/internal/*_i1` → `internal/*_i0`，`internal/*_i0` 不依赖具体 `ld*` 或 `ld*/internal/*_i1`。
- `ld*` 公共包在 `internal/*_i0` 与彼此之上构建；跨包复用应优先使用已有 `ld*` 能力，而不是重新实现。
- 不要引入隐式全局状态，公共工具应保持无业务耦合；新增能力前先确认是否已有可复用的 `ld*` 包。

## 3. 公共包职责

| 包 | 职责 |
| --- | --- |
| `ldasync` | 异步执行与 goroutine 池（`AsyncPool`、`Go`、`GoN`） |
| `ldatomic` | 原子值封装（bool、整数、浮点、指针、`Any[T]` 等） |
| `ldbuf` | 泛型环形缓冲区与阻塞环形缓冲区 |
| `ldbyte` | 字节分类与大小写转换、环形字节缓冲 |
| `ldcmp` | 泛型比较工具（`Compare*`） |
| `ldconv` | 类型转换（`To*` / `As*`、JSON number、decimal 辅助） |
| `ldctx` | context 与日志桥接、context map、超时/取消封装、`Log*` 系列 |
| `ldenum` | 枚举类型辅助（`Enum[T]`） |
| `ldenv` | 基于 `ldenv` struct tag 的环境变量解析 |
| `lderr` | 统一错误码、状态码、错误包装与提取 |
| `ldflag` | 基于 struct tag 的命令行 flag 解析（`FlagSet`、`Parse`、`MustParse`） |
| `ldhook` | 函数、方法与变量的 hook / patch 工具 |
| `ldio` | 行读取器（`LineReader`）与 `Discard` writer |
| `lditer` | 泛型迭代与 `Seq` / `Seq2` 适配工具 |
| `ldlog` | 结构化日志（`Logger`、`Attr`、`Enabler`、`Handler`、截断输出） |
| `ldmath` | 数值工具（`Max`、`Min`、`Sum`、`Abs`、`NaN`、`Inf`） |
| `ldmetric` | metric 上报适配与反射注册（`Adaptor`、`Label`、`Report`） |
| `ldptr` | 指针辅助（`New`、`NewByPtr`、`Get`） |
| `ldrand` | 随机数与随机字节工具 |
| `ldrate` | 限流接口与实现（`Limiter`、`Limiters`） |
| `ldrbtree` | 泛型红黑树与 Map |
| `ldrcfg` | 配置客户端、解析、监听与变更事件 |
| `ldredis` | Redis 命令接口封装与分布式互斥锁 |
| `ldref` | 基于反射的克隆、拷贝、合并、比较工具 |
| `ldsheet` | 表格行读取与 struct 映射 |
| `ldslice` | 泛型切片工具（`Get`、`Contains`、`Filter`、`Index`、`SplitByCount`） |
| `ldsort` | 排序与索引工具（`Index*`） |
| `ldstr` | 字符串转换与替换（`ToSnakeCase`、`ToCamelCase`、`StrMapReplace`） |
| `ldsync` | 同步原语（`Map`、`Once`、`Done`、`LockerPool` 等） |
| `ldtags` | struct tag 解析（`Tags`） |
| `ldtime` | 时间与 `Duration` 工具（日/时/分边界、解析、类型封装） |
| `ldtopk` | Top-K 容器 |
| `ldtrie` | 前缀树（byte / rune，支持忽略大小写与最佳匹配） |

## 4. 内部原语

| 包 | 职责 |
| --- | --- |
| `internal/buf_i0` | 环形缓冲区底层实现，供 `ldbuf`、`ldbyte`、`ldlog` 等复用 |
| `internal/cmp_i0` | 比较与排序相关底层实现，供 `ldcmp`、`ldlog`、`ldslice`、`ldsort` 等复用 |
| `internal/ctx_i0` | context 内部辅助原语 |
| `internal/jsontag_i0` | JSON tag 解析与缓存池 |
| `internal/race_i0` | race 检测辅助 |
| `internal/time_i0` | 时间布局常量与 `Duration` 解析口径 |

## 5. 典型复用关系

- `ldenv`：类型转换复用 `ldconv`，tag 解析复用 `ldtags`，命名转换复用 `ldstr`，指针处理复用 `ldptr`，时间解析复用 `ldtime` 与 `internal/time_i0`。
- `ldsheet`：表格映射复用 `ldtags` 与 `ldconv`。
- `ldredis`：日志走 `ldctx.LogD/E/W` + `ldlog` 字段，错误走 `lderr`，并发与随机 token 复用 `ldasync`、`ldatomic`、`ldrand`、`ldslice`。
- `ldctx`：日志输出复用 `ldlog`，错误判断复用 `lderr`；`ldflag` 与 `ldenv` 一样复用 `ldtags`、`ldconv`、`ldtime`。
- 通用能力统一收敛：类型转换复用 `ldconv`，错误复用 `lderr`，日志复用 `ldlog` 与 `ldctx`，时间解析复用 `ldtime` / `internal/time_i0`。

## 6. 边界约束

- 不修改 `3rd/` 内第三方源码；不修改或提交 `ggt/` submodule 内部代码与指针变化。
- 公共包命名使用 `ld*` 前缀；仓库级内部实现使用 `internal/*_i0` 与 `package *_i0`，包内私有实现使用 `ld*/internal/*_i1` 与 `package *_i1`。内部包目录名必须与 package name 一致。
- 相关规范见 `docs/spec/error-handling.md`、`docs/spec/logging.md`、`docs/spec/testing.md` 与 `docs/foundations/engineering-conventions.md`。
