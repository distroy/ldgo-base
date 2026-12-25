/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"context"
	"time"
)

func (c *Redis[T]) BLPop(ctx context.Context, timeout time.Duration, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.BLPop(ctx, timeout, keys...), c.codec)
}

func (c *Redis[T]) BLMPop(
	ctx context.Context,
	timeout time.Duration,
	direction string,
	count int64,
	keys ...string,
) ValueCmder[KeyValues[string]] {
	return c.backend.BLMPop(ctx, timeout, direction, count, keys...)
}

func (c *Redis[T]) BRPop(ctx context.Context, timeout time.Duration, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.BRPop(ctx, timeout, keys...), c.codec)
}

func (c *Redis[T]) BRPopLPush(
	ctx context.Context,
	source, destination string,
	timeout time.Duration,
) *StringCmd[T] {
	return NewStringCmd(c.backend.BRPopLPush(ctx, source, destination, timeout), c.codec)
}

func (c *Redis[T]) LIndex(ctx context.Context, key string, index int64) *StringCmd[T] {
	return NewStringCmd(c.backend.LIndex(ctx, key, index), c.codec)
}

func (c *Redis[T]) LInsert(ctx context.Context, key, op string, pivot, value T) IntCmder {
	rawPivot, rawValue, err := encodeTwo(c.codec, pivot, value)
	if err != nil {
		return newErrorCmd[int64]("linsert", []any{"linsert", key, op}, err)
	}
	return c.backend.LInsert(ctx, key, op, rawPivot, rawValue)
}

func (c *Redis[T]) LInsertBefore(ctx context.Context, key string, pivot, value T) IntCmder {
	rawPivot, rawValue, err := encodeTwo(c.codec, pivot, value)
	if err != nil {
		return newErrorCmd[int64]("linsert", []any{"linsert", key, "before"}, err)
	}
	return c.backend.LInsertBefore(ctx, key, rawPivot, rawValue)
}

func (c *Redis[T]) LInsertAfter(ctx context.Context, key string, pivot, value T) IntCmder {
	rawPivot, rawValue, err := encodeTwo(c.codec, pivot, value)
	if err != nil {
		return newErrorCmd[int64]("linsert", []any{"linsert", key, "after"}, err)
	}
	return c.backend.LInsertAfter(ctx, key, rawPivot, rawValue)
}

func (c *Redis[T]) LLen(ctx context.Context, key string) IntCmder {
	return c.backend.LLen(ctx, key)
}

func (c *Redis[T]) LMPop(
	ctx context.Context,
	direction string,
	count int64,
	keys ...string,
) ValueCmder[KeyValues[string]] {
	return c.backend.LMPop(ctx, direction, count, keys...)
}

func (c *Redis[T]) LPop(ctx context.Context, key string) *StringCmd[T] {
	return NewStringCmd(c.backend.LPop(ctx, key), c.codec)
}

func (c *Redis[T]) LPopCount(ctx context.Context, key string, count int) StringSliceCmder {
	return c.backend.LPopCount(ctx, key, count)
}

func (c *Redis[T]) LPos(ctx context.Context, key, value string, args LPosArgs) IntCmder {
	return c.backend.LPos(ctx, key, value, args)
}

func (c *Redis[T]) LPosCount(
	ctx context.Context,
	key, value string,
	count int64,
	args LPosArgs,
) IntSliceCmder {
	return c.backend.LPosCount(ctx, key, value, count, args)
}

func (c *Redis[T]) LPush(ctx context.Context, key string, values ...T) IntCmder {
	return c.lpush(ctx, "lpush", key, values, c.backend.LPush)
}

func (c *Redis[T]) LPushX(ctx context.Context, key string, values ...T) IntCmder {
	return c.lpush(ctx, "lpush", key, values, c.backend.LPushX)
}

func (c *Redis[T]) LRange(ctx context.Context, key string, start, stop int64) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.LRange(ctx, key, start, stop), c.codec)
}

func (c *Redis[T]) LRem(ctx context.Context, key string, count int64, value T) IntCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[int64]("lrem", []any{"lrem", key}, err)
	}
	return c.backend.LRem(ctx, key, count, raw)
}

func (c *Redis[T]) LSet(ctx context.Context, key string, index int64, value T) ValueCmder[string] {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[string]("lset", []any{"lset", key, index}, err)
	}
	return c.backend.LSet(ctx, key, index, raw)
}

func (c *Redis[T]) LTrim(ctx context.Context, key string, start, stop int64) ValueCmder[string] {
	return c.backend.LTrim(ctx, key, start, stop)
}

func (c *Redis[T]) RPop(ctx context.Context, key string) *StringCmd[T] {
	return NewStringCmd(c.backend.RPop(ctx, key), c.codec)
}

func (c *Redis[T]) RPopCount(ctx context.Context, key string, count int) StringSliceCmder {
	return c.backend.RPopCount(ctx, key, count)
}

func (c *Redis[T]) RPopLPush(ctx context.Context, source, destination string) *StringCmd[T] {
	return NewStringCmd(c.backend.RPopLPush(ctx, source, destination), c.codec)
}

func (c *Redis[T]) RPush(ctx context.Context, key string, values ...T) IntCmder {
	return c.lpush(ctx, "rpush", key, values, c.backend.RPush)
}

func (c *Redis[T]) RPushX(ctx context.Context, key string, values ...T) IntCmder {
	return c.lpush(ctx, "rpush", key, values, c.backend.RPushX)
}

func (c *Redis[T]) LMove(
	ctx context.Context,
	source, destination, srcpos, destpos string,
) StringCmder {
	return c.backend.LMove(ctx, source, destination, srcpos, destpos)
}

func (c *Redis[T]) BLMove(
	ctx context.Context,
	source, destination, srcpos, destpos string,
	timeout time.Duration,
) StringCmder {
	return c.backend.BLMove(ctx, source, destination, srcpos, destpos, timeout)
}

type pushCall func(context.Context, string, ...any) IntCmder

func (c *Redis[T]) lpush(
	ctx context.Context,
	name, key string,
	values []T,
	call pushCall,
) IntCmder {
	raw, err := encodeSlice(c.codec, values)
	if err != nil {
		return newErrorCmd[int64](name, []any{name, key}, err)
	}
	return call(ctx, key, raw...)
}
