/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"context"
	"sort"
	"time"

	"github.com/distroy/ldgo-base/ldcodec"
)

type Redis[T comparable] struct {
	backend Backend
	codec   ldcodec.Codec[T]
}

func New[T comparable](backend Backend, codec ldcodec.Codec[T]) *Redis[T] {
	return &Redis[T]{
		backend: backend,
		codec:   codec,
	}
}

func (c *Redis[T]) Backend() Backend        { return c.backend }
func (c *Redis[T]) Codec() ldcodec.Codec[T] { return c.codec }

func (c *Redis[T]) Append(ctx context.Context, key, value string) IntCmder {
	return c.backend.Append(ctx, key, value)
}

func (c *Redis[T]) Decr(ctx context.Context, key string) IntCmder {
	return c.backend.Decr(ctx, key)
}

func (c *Redis[T]) DecrBy(ctx context.Context, key string, decrement int64) IntCmder {
	return c.backend.DecrBy(ctx, key, decrement)
}

func (c *Redis[T]) Get(ctx context.Context, key string) *StringCmd[T] {
	return NewStringCmd(c.backend.Get(ctx, key), c.codec)
}

func (c *Redis[T]) GetRange(ctx context.Context, key string, start, end int64) StringCmder {
	return c.backend.GetRange(ctx, key, start, end)
}

func (c *Redis[T]) GetSet(ctx context.Context, key string, value T) *StringCmd[T] {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		args := []any{"getset", key}
		return NewStringCmd(newErrorCmd[string]("getset", args, err), c.codec)
	}
	return NewStringCmd(c.backend.GetSet(ctx, key, raw), c.codec)
}

func (c *Redis[T]) GetEx(ctx context.Context, key string, expiration time.Duration) StringCmder {
	return c.backend.GetEx(ctx, key, expiration)
}

func (c *Redis[T]) GetDel(ctx context.Context, key string) StringCmder {
	return c.backend.GetDel(ctx, key)
}

func (c *Redis[T]) Incr(ctx context.Context, key string) IntCmder {
	return c.backend.Incr(ctx, key)
}

func (c *Redis[T]) IncrBy(ctx context.Context, key string, value int64) IntCmder {
	return c.backend.IncrBy(ctx, key, value)
}

func (c *Redis[T]) IncrByFloat(ctx context.Context, key string, value float64) FloatCmder {
	return c.backend.IncrByFloat(ctx, key, value)
}

func (c *Redis[T]) MGet(ctx context.Context, keys ...string) *SliceCmd[T] {
	return NewSliceCmd(c.backend.MGet(ctx, keys...), c.codec)
}

func (c *Redis[T]) MSet(ctx context.Context, key string, value T) ValueCmder[string] {
	return c.mset(ctx, "mset", []Pair[T]{{First: key, Second: value}}, c.backend.MSet)
}

func (c *Redis[T]) MSetPairs(ctx context.Context, pairs ...Pair[T]) ValueCmder[string] {
	return c.mset(ctx, "mset", pairs, c.backend.MSet)
}

func (c *Redis[T]) MSetMap(ctx context.Context, keyVals map[string]T) ValueCmder[string] {
	return c.mset(ctx, "mset", mapToPairs(keyVals), c.backend.MSet)
}

func (c *Redis[T]) MSetNX(ctx context.Context, key string, value T) BoolCmder {
	return c.msetNX(ctx, []Pair[T]{{First: key, Second: value}})
}

func (c *Redis[T]) MSetNXPairs(ctx context.Context, pairs ...Pair[T]) BoolCmder {
	return c.msetNX(ctx, pairs)
}

func (c *Redis[T]) MSetNXMap(ctx context.Context, keyVals map[string]T) BoolCmder {
	return c.msetNX(ctx, mapToPairs(keyVals))
}

func (c *Redis[T]) Set(ctx context.Context, key string, value T, expiration time.Duration) ValueCmder[string] {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		args := []any{"set", key}
		return newErrorCmd[string]("set", args, err)
	}
	return c.backend.Set(ctx, key, raw, expiration)
}

func (c *Redis[T]) SetArgs(ctx context.Context, key string, value T, args SetArgs) ValueCmder[string] {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		return newErrorCmd[string]("set", []any{"set", key}, err)
	}
	return c.backend.SetArgs(ctx, key, raw, args)
}

func (c *Redis[T]) SetEx(ctx context.Context, key string, value T, expiration time.Duration) ValueCmder[string] {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		args := []any{"setex", key}
		return newErrorCmd[string]("setex", args, err)
	}
	return c.backend.SetEx(ctx, key, raw, expiration)
}

func (c *Redis[T]) SetNX(ctx context.Context, key string, value T, expiration time.Duration) BoolCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		args := []any{"setnx", key}
		return newErrorCmd[bool]("setnx", args, err)
	}
	return c.backend.SetNX(ctx, key, raw, expiration)
}

func (c *Redis[T]) SetXX(ctx context.Context, key string, value T, expiration time.Duration) BoolCmder {
	raw, err := encodeString(c.codec, value)
	if err != nil {
		args := []any{"setxx", key}
		return newErrorCmd[bool]("setxx", args, err)
	}
	return c.backend.SetXX(ctx, key, raw, expiration)
}

func (c *Redis[T]) SetRange(ctx context.Context, key string, offset int64, value string) IntCmder {
	return c.backend.SetRange(ctx, key, offset, value)
}

func (c *Redis[T]) StrLen(ctx context.Context, key string) IntCmder {
	return c.backend.StrLen(ctx, key)
}

type commandCall func(context.Context, ...any) ValueCmder[string]

func (c *Redis[T]) mset(
	ctx context.Context,
	name string,
	pairs []Pair[T],
	call commandCall,
) ValueCmder[string] {
	args, err := encodePairs(c.codec, pairs)
	if err != nil {
		return newErrorCmd[string](name, append([]any{name}, args...), err)
	}
	return call(ctx, args...)
}

func (c *Redis[T]) msetNX(ctx context.Context, pairs []Pair[T]) BoolCmder {
	args, err := encodePairs(c.codec, pairs)
	if err != nil {
		return newErrorCmd[bool]("msetnx", append([]any{"msetnx"}, args...), err)
	}
	return c.backend.MSetNX(ctx, args...)
}

func mapToPairs[T any](m map[string]T) []Pair[T] {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]Pair[T], 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, Pair[T]{First: key, Second: m[key]})
	}
	return pairs
}
