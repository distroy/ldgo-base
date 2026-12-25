# 日志规范

本文件是 `ldgo-base` 日志相关的 Specification，约束公共包使用结构化日志与上下文透传的方式。实现以 `ldlog` 与 `ldctx` 为准。

## 1. 硬性规则

1. 日志统一走 `ldlog`，不得在公共包中引入新的日志库或使用 `fmt.Print*` 直接输出。
2. 结构化字段统一使用 `ldlog.Attr` 构造器，例如 `ldlog.String`、`ldlog.Int64`、`ldlog.Duration`、`ldlog.Time`、`ldlog.Error`、`ldlog.Group`、`ldlog.Any` 等；禁止拼接非结构化长字符串代替字段。
3. 与请求或调用链相关的日志统一走 `ldctx`：
   - 通过 `ldctx.WithLogger`、`ldctx.WithLogAttrs`、`ldctx.WithSequence`、`ldctx.WithLogEnabler` 注入上下文；
   - 输出使用 `ldctx.LogT/LogD/LogI/LogW/LogE/LogP` 或对应的 `Log*f` 系列方法，保持 `context.Context` 在整条链路透传。
4. 关键链路记录可定位的结构化信息（如 `key`、`token`、耗时、队列积压、错误原因等），同一链路中字段名保持稳定一致，便于关联检索。
5. 不得在日志中输出真实凭证、密钥、密码或个人敏感信息。
6. 错误对象使用 `ldlog.Error(err)` 记录，保留错误链与 `code` 信息，便于与 `lderr` 配合排查。
7. 日志级别语义保持一致：调试细节用 `D`，正常关键节点用 `I`，可恢复异常用 `W`，错误或失败路径用 `E`。

## 2. Few-shot

正例：在上下文中附加关联字段，使用结构化 `Attr` 记录错误与定位信息。

```go
ctx = ldctx.WithLogger(ctx, nil, ldlog.String("key", key), ldlog.String("token", token))

if err := m.internalLock(ctx, key, token); err != nil {
	ldctx.LogE(ctx, "[ldredis] mutex lock fail", ldlog.Error(err))
	return err
}
```

反例：通过字符串拼接输出结构化信息，丢失字段语义与可检索性。

```go
// 反例：无法按字段过滤，且字段名不稳定
ldctx.LogEf(ctx, "mutex lock fail, key=%s, err=%v", key, err)
```

## 3. 验证

- 单元测试：`go test ./ldlog/... ./ldctx/...`
- 仓库编译：`go build ./...`
