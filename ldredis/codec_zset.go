/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"context"
	"time"

	"github.com/distroy/ldgo-base/ldcodec"
)

func (c *Redis[T]) BZPopMax(
	ctx context.Context,
	timeout time.Duration,
	keys ...string,
) *ZMemberWithKeyCmd[T] {
	return NewZMemberWithKeyCmd(c.backend.BZPopMax(ctx, timeout, keys...), c.codec)
}

func (c *Redis[T]) BZPopMin(
	ctx context.Context,
	timeout time.Duration,
	keys ...string,
) *ZMemberWithKeyCmd[T] {
	return NewZMemberWithKeyCmd(c.backend.BZPopMin(ctx, timeout, keys...), c.codec)
}

func (c *Redis[T]) BZMPop(
	ctx context.Context,
	timeout time.Duration,
	order string,
	count int64,
	keys ...string,
) *ZMemberSliceWithKeyCmd[T] {
	return NewZMemberSliceWithKeyCmd(c.backend.BZMPop(ctx, timeout, order, count, keys...), c.codec)
}

func (c *Redis[T]) ZAdd(ctx context.Context, key string, members ...ZMember[T]) IntCmder {
	return c.zadd(ctx, "zadd", key, ZAddArgs[T]{Members: members})
}

func (c *Redis[T]) ZAddLT(ctx context.Context, key string, members ...ZMember[T]) IntCmder {
	return c.zadd(ctx, "zadd", key, ZAddArgs[T]{LT: true, Members: members})
}

func (c *Redis[T]) ZAddGT(ctx context.Context, key string, members ...ZMember[T]) IntCmder {
	return c.zadd(ctx, "zadd", key, ZAddArgs[T]{GT: true, Members: members})
}

func (c *Redis[T]) ZAddNX(ctx context.Context, key string, members ...ZMember[T]) IntCmder {
	return c.zadd(ctx, "zadd", key, ZAddArgs[T]{NX: true, Members: members})
}

func (c *Redis[T]) ZAddXX(ctx context.Context, key string, members ...ZMember[T]) IntCmder {
	return c.zadd(ctx, "zadd", key, ZAddArgs[T]{XX: true, Members: members})
}

func (c *Redis[T]) ZAddArgs(ctx context.Context, key string, args ZAddArgs[T]) IntCmder {
	raw, err := encodeZAddArgs(c.codec, args)
	if err != nil {
		return newErrorCmd[int64]("zadd", []any{"zadd", key}, err)
	}
	return c.backend.ZAdd(ctx, key, raw)
}

func (c *Redis[T]) ZAddArgsIncr(ctx context.Context, key string, args ZAddArgs[T]) FloatCmder {
	raw, err := encodeZAddArgs(c.codec, args)
	if err != nil {
		return newErrorCmd[float64]("zadd", []any{"zadd", key, "incr"}, err)
	}
	return c.backend.ZAddArgsIncr(ctx, key, raw)
}

func (c *Redis[T]) ZCard(ctx context.Context, key string) IntCmder {
	return c.backend.ZCard(ctx, key)
}

func (c *Redis[T]) ZCount(ctx context.Context, key, min, max string) IntCmder {
	return c.backend.ZCount(ctx, key, min, max)
}

func (c *Redis[T]) ZLexCount(ctx context.Context, key, min, max string) IntCmder {
	return c.backend.ZLexCount(ctx, key, min, max)
}

func (c *Redis[T]) ZIncrBy(
	ctx context.Context,
	key string,
	increment float64,
	member T,
) FloatCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[float64]("zincrby", []any{"zincrby", key}, err)
	}
	return c.backend.ZIncrBy(ctx, key, increment, raw)
}

func (c *Redis[T]) ZInter(ctx context.Context, store *ZStore) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZInter(ctx, storeValue(store)), c.codec)
}

func (c *Redis[T]) ZInterWithScores(ctx context.Context, store *ZStore) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZInterWithScores(ctx, storeValue(store)), c.codec)
}

func (c *Redis[T]) ZInterCard(ctx context.Context, limit int64, keys ...string) IntCmder {
	return c.backend.ZInterCard(ctx, limit, keys...)
}

func (c *Redis[T]) ZInterStore(
	ctx context.Context,
	destination string,
	store *ZStore,
) IntCmder {
	return c.backend.ZInterStore(ctx, destination, storeValue(store))
}

func (c *Redis[T]) ZMPop(
	ctx context.Context,
	order string,
	count int64,
	keys ...string,
) *ZMemberSliceWithKeyCmd[T] {
	return NewZMemberSliceWithKeyCmd(c.backend.ZMPop(ctx, order, count, keys...), c.codec)
}

func (c *Redis[T]) ZMScore(ctx context.Context, key string, members ...T) FloatSliceCmder {
	raw, err := encodeSliceString(c.codec, members)
	if err != nil {
		return newErrorCmd[[]float64]("zmscore", []any{"zmscore", key}, err)
	}
	return c.backend.ZMScore(ctx, key, raw...)
}

func (c *Redis[T]) ZPopMax(ctx context.Context, key string, count ...int64) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZPopMax(ctx, key, count...), c.codec)
}

func (c *Redis[T]) ZPopMin(ctx context.Context, key string, count ...int64) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZPopMin(ctx, key, count...), c.codec)
}

func (c *Redis[T]) ZRange(ctx context.Context, key string, start, stop int64) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRange(ctx, key, start, stop), c.codec)
}

func (c *Redis[T]) ZRangeWithScores(
	ctx context.Context,
	key string,
	start, stop int64,
) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRangeWithScores(ctx, key, start, stop), c.codec)
}

func (c *Redis[T]) ZRangeByScore(ctx context.Context, key string, opt *ZRangeBy) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRangeByScore(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRangeByLex(ctx context.Context, key string, opt *ZRangeBy) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRangeByLex(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRangeByScoreWithScores(
	ctx context.Context,
	key string,
	opt *ZRangeBy,
) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRangeByScoreWithScores(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRangeArgs(ctx context.Context, z ZRangeArgs) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRangeArgs(ctx, z), c.codec)
}

func (c *Redis[T]) ZRangeArgsWithScores(ctx context.Context, z ZRangeArgs) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRangeArgsWithScores(ctx, z), c.codec)
}

func (c *Redis[T]) ZRangeStore(ctx context.Context, dstKey string, z ZRangeArgs) IntCmder {
	return c.backend.ZRangeStore(ctx, dstKey, z)
}

func (c *Redis[T]) ZRank(ctx context.Context, key string, member T) IntCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[int64]("zrank", []any{"zrank", key}, err)
	}
	return c.backend.ZRank(ctx, key, raw)
}

func (c *Redis[T]) ZRankWithScore(
	ctx context.Context,
	key string,
	member T,
) ValueCmder[RankScore] {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[RankScore]("zrank", []any{"zrank", key, "withscore"}, err)
	}
	return c.backend.ZRankWithScore(ctx, key, raw)
}

func (c *Redis[T]) ZRem(ctx context.Context, key string, members ...T) IntCmder {
	raw, err := encodeSliceString(c.codec, members)
	if err != nil {
		return newErrorCmd[int64]("zrem", []any{"zrem", key}, err)
	}
	return c.backend.ZRem(ctx, key, raw...)
}

func (c *Redis[T]) ZRemRangeByRank(
	ctx context.Context,
	key string,
	start, stop int64,
) IntCmder {
	return c.backend.ZRemRangeByRank(ctx, key, start, stop)
}

func (c *Redis[T]) ZRemRangeByScore(ctx context.Context, key, min, max string) IntCmder {
	return c.backend.ZRemRangeByScore(ctx, key, min, max)
}

func (c *Redis[T]) ZRemRangeByLex(ctx context.Context, key, min, max string) IntCmder {
	return c.backend.ZRemRangeByLex(ctx, key, min, max)
}

func (c *Redis[T]) ZRevRange(
	ctx context.Context,
	key string,
	start, stop int64,
) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRevRange(ctx, key, start, stop), c.codec)
}

func (c *Redis[T]) ZRevRangeWithScores(
	ctx context.Context,
	key string,
	start, stop int64,
) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRevRangeWithScores(ctx, key, start, stop), c.codec)
}

func (c *Redis[T]) ZRevRangeByScore(
	ctx context.Context,
	key string,
	opt *ZRangeBy,
) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRevRangeByScore(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRevRangeByLex(
	ctx context.Context,
	key string,
	opt *ZRangeBy,
) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRevRangeByLex(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRevRangeByScoreWithScores(
	ctx context.Context,
	key string,
	opt *ZRangeBy,
) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRevRangeByScoreWithScores(ctx, key, opt), c.codec)
}

func (c *Redis[T]) ZRevRank(ctx context.Context, key string, member T) IntCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[int64]("zrevrank", []any{"zrevrank", key}, err)
	}
	return c.backend.ZRevRank(ctx, key, raw)
}

func (c *Redis[T]) ZRevRankWithScore(
	ctx context.Context,
	key string,
	member T,
) ValueCmder[RankScore] {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[RankScore]("zrevrank", []any{"zrevrank", key, "withscore"}, err)
	}
	return c.backend.ZRevRankWithScore(ctx, key, raw)
}

func (c *Redis[T]) ZScore(ctx context.Context, key string, member T) FloatCmder {
	raw, err := encodeString(c.codec, member)
	if err != nil {
		return newErrorCmd[float64]("zscore", []any{"zscore", key}, err)
	}
	return c.backend.ZScore(ctx, key, raw)
}

func (c *Redis[T]) ZUnionStore(ctx context.Context, dest string, store *ZStore) IntCmder {
	return c.backend.ZUnionStore(ctx, dest, storeValue(store))
}

func (c *Redis[T]) ZRandMember(ctx context.Context, key string, count int) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZRandMember(ctx, key, count), c.codec)
}

func (c *Redis[T]) ZRandMemberWithScores(
	ctx context.Context,
	key string,
	count int,
) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZRandMemberWithScores(ctx, key, count), c.codec)
}

func (c *Redis[T]) ZUnion(ctx context.Context, store ZStore) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZUnion(ctx, store), c.codec)
}

func (c *Redis[T]) ZUnionWithScores(ctx context.Context, store ZStore) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZUnionWithScores(ctx, store), c.codec)
}

func (c *Redis[T]) ZDiff(ctx context.Context, keys ...string) *TypeSliceCmd[T] {
	return NewTypeSliceCmd(c.backend.ZDiff(ctx, keys...), c.codec)
}

func (c *Redis[T]) ZDiffWithScores(ctx context.Context, keys ...string) *ZMemberSliceCmd[T] {
	return NewZMemberSliceCmd(c.backend.ZDiffWithScores(ctx, keys...), c.codec)
}

func (c *Redis[T]) ZDiffStore(ctx context.Context, destination string, keys ...string) IntCmder {
	return c.backend.ZDiffStore(ctx, destination, keys...)
}

func (c *Redis[T]) ZScan(
	ctx context.Context,
	key string,
	cursor uint64,
	match string,
	count int64,
) ValueCmder[ScanResult] {
	return c.backend.ZScan(ctx, key, cursor, match, count)
}

func (c *Redis[T]) zadd(
	ctx context.Context,
	name, key string,
	args ZAddArgs[T],
) IntCmder {
	raw, err := encodeZAddArgs(c.codec, args)
	if err != nil {
		return newErrorCmd[int64](name, []any{name, key}, err)
	}
	return c.backend.ZAdd(ctx, key, raw)
}

func encodeZAddArgs[T any](codec ldcodec.Codec[T], args ZAddArgs[T]) (ZAddArgs[string], error) {
	members, err := encodeZMembers(codec, args.Members)
	if err != nil {
		return ZAddArgs[string]{}, err
	}
	return ZAddArgs[string]{
		NX:      args.NX,
		XX:      args.XX,
		LT:      args.LT,
		GT:      args.GT,
		Ch:      args.Ch,
		Members: members,
	}, nil
}

func storeValue(store *ZStore) ZStore {
	if store == nil {
		return ZStore{}
	}
	return *store
}
