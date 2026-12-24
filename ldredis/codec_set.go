/*
 * Copyright (C) distroy
 */

package ldredis

import "context"

func (c *Redis[T]) SAdd(ctx context.Context, key string, members ...T) IntCmder {
	raw, err := encodeSlice(c.codec, members)
	if err != nil {
		return newErrorCmd[int64]("sadd", []any{"sadd", key}, err)
	}
	return c.backend.SAdd(ctx, key, raw...)
}

func (c *Redis[T]) SCard(ctx context.Context, key string) IntCmder {
	return c.backend.SCard(ctx, key)
}

func (c *Redis[T]) SDiff(ctx context.Context, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SDiff(ctx, keys...), c.codec)
}

func (c *Redis[T]) SDiffStore(ctx context.Context, destination string, keys ...string) IntCmder {
	return c.backend.SDiffStore(ctx, destination, keys...)
}

func (c *Redis[T]) SInter(ctx context.Context, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SInter(ctx, keys...), c.codec)
}

func (c *Redis[T]) SInterCard(ctx context.Context, limit int64, keys ...string) IntCmder {
	return c.backend.SInterCard(ctx, limit, keys...)
}

func (c *Redis[T]) SInterStore(ctx context.Context, destination string, keys ...string) IntCmder {
	return c.backend.SInterStore(ctx, destination, keys...)
}

func (c *Redis[T]) SIsMember(ctx context.Context, key string, member T) BoolCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[bool]("sismember", []any{"sismember", key}, err)
	}
	return c.backend.SIsMember(ctx, key, raw)
}

func (c *Redis[T]) SMIsMember(ctx context.Context, key string, members ...T) BoolSliceCmder {
	raw, err := encodeSlice(c.codec, members)
	if err != nil {
		return newErrorCmd[[]bool]("smismember", []any{"smismember", key}, err)
	}
	return c.backend.SMIsMember(ctx, key, raw...)
}

func (c *Redis[T]) SMembers(ctx context.Context, key string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SMembers(ctx, key), c.codec)
}

func (c *Redis[T]) SMembersMap(ctx context.Context, key string) *TypeSetCmd[T] {
	return NewTypeSetCmd(c.backend.SMembersMap(ctx, key), c.codec)
}

func (c *Redis[T]) SMove(ctx context.Context, source, destination string, member T) BoolCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[bool]("smove", []any{"smove", source, destination}, err)
	}
	return c.backend.SMove(ctx, source, destination, raw)
}

func (c *Redis[T]) SPop(ctx context.Context, key string) *StringCmd[T] {
	return NewStringCmd(c.backend.SPop(ctx, key), c.codec)
}

func (c *Redis[T]) SPopN(ctx context.Context, key string, count int64) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SPopN(ctx, key, count), c.codec)
}

func (c *Redis[T]) SRandMember(ctx context.Context, key string) *StringCmd[T] {
	return NewStringCmd(c.backend.SRandMember(ctx, key), c.codec)
}

func (c *Redis[T]) SRandMemberN(ctx context.Context, key string, count int64) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SRandMemberN(ctx, key, count), c.codec)
}

func (c *Redis[T]) SRem(ctx context.Context, key string, members ...T) IntCmder {
	raw, err := encodeSlice(c.codec, members)
	if err != nil {
		return newErrorCmd[int64]("srem", []any{"srem", key}, err)
	}
	return c.backend.SRem(ctx, key, raw...)
}

func (c *Redis[T]) SScan(
	ctx context.Context,
	key string,
	cursor uint64,
	match string,
	count int64,
) ValueCmder[ScanResult] {
	return c.backend.SScan(ctx, key, cursor, match, count)
}

func (c *Redis[T]) SUnion(ctx context.Context, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.SUnion(ctx, keys...), c.codec)
}

func (c *Redis[T]) SUnionStore(ctx context.Context, destination string, keys ...string) IntCmder {
	return c.backend.SUnionStore(ctx, destination, keys...)
}
