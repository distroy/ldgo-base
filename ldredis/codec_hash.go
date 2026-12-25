/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"context"
)

func (c *Redis[T]) HDel(ctx context.Context, key string, fields ...string) IntCmder {
	return c.backend.HDel(ctx, key, fields...)
}

func (c *Redis[T]) HExists(ctx context.Context, key, field string) BoolCmder {
	return c.backend.HExists(ctx, key, field)
}

func (c *Redis[T]) HGet(ctx context.Context, key, field string) *StringCmd[T] {
	return NewStringCmd(c.backend.HGet(ctx, key, field), c.codec)
}

func (c *Redis[T]) HGetAll(ctx context.Context, key string) *MapStringTypeCmd[T] {
	return NewMapStringTypeCmd(c.backend.HGetAll(ctx, key), c.codec)
}

func (c *Redis[T]) HIncrBy(ctx context.Context, key, field string, incr int64) IntCmder {
	return c.backend.HIncrBy(ctx, key, field, incr)
}

func (c *Redis[T]) HIncrByFloat(ctx context.Context, key, field string, incr float64) FloatCmder {
	return c.backend.HIncrByFloat(ctx, key, field, incr)
}

func (c *Redis[T]) HKeys(ctx context.Context, key string) StringSliceCmder {
	return c.backend.HKeys(ctx, key)
}

func (c *Redis[T]) HLen(ctx context.Context, key string) IntCmder {
	return c.backend.HLen(ctx, key)
}

func (c *Redis[T]) HMGet(ctx context.Context, key string, fields ...string) *SliceCmd[T] {
	return NewSliceCmd(c.backend.HMGet(ctx, key, fields...), c.codec)
}

func (c *Redis[T]) HSet(ctx context.Context, key, field string, value T) IntCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[int64]("hset", []any{"hset", key, field}, err)
	}
	return c.backend.HSet(ctx, key, field, raw)
}

func (c *Redis[T]) HSetPairs(ctx context.Context, key string, fields ...Pair[T]) IntCmder {
	return c.hsetPairs(ctx, "hset", key, fields)
}

func (c *Redis[T]) HSetMap(ctx context.Context, key string, fields map[string]T) IntCmder {
	return c.hsetPairs(ctx, "hset", key, mapToPairs(fields))
}

func (c *Redis[T]) HMSet(ctx context.Context, key, field string, value T) BoolCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[bool]("hmset", []any{"hmset", key, field}, err)
	}
	return c.backend.HMSet(ctx, key, field, raw)
}

func (c *Redis[T]) HMSetPairs(ctx context.Context, key string, fields ...Pair[T]) BoolCmder {
	return c.hmsetPairs(ctx, key, fields)
}

func (c *Redis[T]) HMSetMap(ctx context.Context, key string, fields map[string]T) BoolCmder {
	return c.hmsetPairs(ctx, key, mapToPairs(fields))
}

func (c *Redis[T]) HSetNX(ctx context.Context, key, field string, value T) BoolCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[bool]("hsetnx", []any{"hsetnx", key, field}, err)
	}
	return c.backend.HSetNX(ctx, key, field, raw)
}

func (c *Redis[T]) HScan(
	ctx context.Context,
	key string,
	cursor uint64,
	match string,
	count int64,
) ValueCmder[ScanResult] {
	return c.backend.HScan(ctx, key, cursor, match, count)
}

func (c *Redis[T]) HVals(ctx context.Context, key string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.HVals(ctx, key), c.codec)
}

func (c *Redis[T]) HRandField(ctx context.Context, key string, count int) StringSliceCmder {
	return c.backend.HRandField(ctx, key, count)
}

func (c *Redis[T]) HRandFieldWithValues(ctx context.Context, key string, count int) *KeyValueSliceCmd[T] {
	return NewKeyValueSliceCmd(c.backend.HRandFieldWithValues(ctx, key, count), c.codec)
}

func (c *Redis[T]) hsetPairs(ctx context.Context, name, key string, pairs []Pair[T]) IntCmder {
	args, err := encodePairs(c.codec, pairs)
	if err != nil {
		return newErrorCmd[int64](name, append([]any{name, key}, args...), err)
	}
	return c.backend.HSet(ctx, key, args...)
}

func (c *Redis[T]) hmsetPairs(ctx context.Context, key string, pairs []Pair[T]) BoolCmder {
	args, err := encodePairs(c.codec, pairs)
	if err != nil {
		return newErrorCmd[bool]("hmset", append([]any{"hmset", key}, args...), err)
	}
	return c.backend.HMSet(ctx, key, args...)
}
