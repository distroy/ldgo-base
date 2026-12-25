# 错误处理规范

本文件是 `ldgo-base` 错误处理相关的 Specification，约束对外公共 API 的错误归一化、错误码声明与错误判断方式。实现以 `lderr` 包为准，错误码清单以 `lderr/errors.go` 为准。

## 1. 适用范围

适用于所有 `ld*` 公共包对外暴露的函数与方法，以及包内需要向上返回错误的调用链。

## 2. 硬性规则

1. 对外公共函数只返回 `lderr` 体系内归一化后的错误，不得直接暴露标准库、协议层或第三方库（如 `context`、`net/http`、Redis 客户端）的原始错误。
2. 底层错误统一使用 `lderr.Wrap(err, lderr.ErrXxx)` 归一化：
   - `err == nil` 时返回 `nil`；
   - `err` 已是 `lderr.Error` 时直接透传；
   - 未携带 `code` / `status` 时使用传入的 `lderr.ErrXxx` 补齐，未传入时默认 `lderr.ErrUnkown`；
   - 保留原始错误链，便于通过 `lderr.Is` 追溯。
3. 新增错误码必须声明在 `lderr/errors.go`，遵守既有分区与编号规范（当前错误码范围 `[-1, -999]`），不得复用已占用编号，也不得在业务包内自行定义 `lderr` 编号段。
4. 错误判断统一使用 `lderr.Is` / `lderr.In`；成功判断使用 `lderr.IsSuccess`（`nil` 或 `code == 0` 均视为成功）。
5. 读取错误信息统一使用 `lderr.GetCode`、`lderr.GetStatus`、`lderr.GetMessage`、`lderr.GetDetails`、`lderr.GetExtra`，不要自行断言底层错误类型。
6. 需要补充上下文时使用 `lderr.WithDetail` / `lderr.WithDetails` / `lderr.WithExtra`；需要替换对外 message 时使用 `lderr.Override`，不得改变既有 `code` / `status` 语义。
7. 错误处理保持 fail-fast；配置、初始化或解析失败不得静默吞错。

## 3. 错误码分区（参考）

`lderr/errors.go` 中已占用的主要分区：

| 范围 | 含义 |
| --- | --- |
| `-1` ~ `-34` | 通用错误、context、反射、数值与模板解析、文件读取 |
| `-51` ~ `-52` | 序列化 / 反序列化 |
| `-101` ~ `-104` | HTTP 状态语义 |
| `-201` ~ `-204` | 请求解析与校验 |
| `-301` ~ `-314` | HTTP 调用与 RPC |
| `-801` ~ `-833` | 数据、数据库、缓存与缓存互斥 |

新增错误码前先检查 `lderr/errors.go` 现有编号；具体分区以该文件当前内容为准。

## 4. Few-shot

正例：将底层错误归一化为 `lderr` 错误码，并保留原始原因链。

```go
if err := cli.SetNX(ctx, key, token, ttl).Err(); err != nil {
	ldctx.LogE(ctx, "[ldredis] mutex setnx fail", ldlog.Error(err))
	return lderr.Wrap(err, lderr.ErrCacheRead)
}
```

反例：公共 API 直接返回第三方客户端或传输层原始错误。

```go
// 反例：调用方无法通过 lderr.GetCode / lderr.Is 做统一判断
return cli.SetNX(ctx, key, token, ttl).Err()
```

正例：错误码声明在 `lderr/errors.go` 既有分区内。

```go
ErrDataNotFound = newInt(http.StatusOK, -801, "data not found")
```

## 5. 验证

- 单元测试：`go test ./lderr/...`
- 仓库编译：`go build ./...`
