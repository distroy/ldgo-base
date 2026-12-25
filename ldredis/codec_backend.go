/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"context"
	"time"
)

type StringGetter interface {
	Get(ctx context.Context, key string) StringCmder
	GetSet(ctx context.Context, key string, value string) StringCmder
}

type StringSetter interface {
	Set(ctx context.Context, key string, value string, expiration time.Duration) ValueCmder[string]
	SetEx(ctx context.Context, key string, value string, expiration time.Duration) ValueCmder[string]
	SetNX(ctx context.Context, key string, value string, expiration time.Duration) BoolCmder
	SetXX(ctx context.Context, key string, value string, expiration time.Duration) BoolCmder
}

type StringBatch interface {
	MGet(ctx context.Context, keys ...string) ValueCmder[[]any]
	MSet(ctx context.Context, values ...any) ValueCmder[string]
	MSetNX(ctx context.Context, values ...any) BoolCmder
}

type StringBackend interface {
	StringGetter
	StringSetter
	StringBatch

	Append(ctx context.Context, key, value string) IntCmder
	Decr(ctx context.Context, key string) IntCmder
	DecrBy(ctx context.Context, key string, decrement int64) IntCmder
	GetRange(ctx context.Context, key string, start, end int64) StringCmder
	GetEx(ctx context.Context, key string, expiration time.Duration) StringCmder
	GetDel(ctx context.Context, key string) StringCmder
	Incr(ctx context.Context, key string) IntCmder
	IncrBy(ctx context.Context, key string, value int64) IntCmder
	IncrByFloat(ctx context.Context, key string, value float64) FloatCmder
	SetArgs(ctx context.Context, key, value string, args SetArgs) ValueCmder[string]
	SetRange(ctx context.Context, key string, offset int64, value string) IntCmder
	StrLen(ctx context.Context, key string) IntCmder
}

type HashBackend interface {
	HDel(ctx context.Context, key string, fields ...string) IntCmder
	HExists(ctx context.Context, key, field string) BoolCmder
	HGet(ctx context.Context, key, field string) StringCmder
	HGetAll(ctx context.Context, key string) ValueCmder[map[string]string]
	HIncrBy(ctx context.Context, key, field string, incr int64) IntCmder
	HIncrByFloat(ctx context.Context, key, field string, incr float64) FloatCmder
	HKeys(ctx context.Context, key string) StringSliceCmder
	HLen(ctx context.Context, key string) IntCmder
	HMGet(ctx context.Context, key string, fields ...string) ValueCmder[[]any]
	HSet(ctx context.Context, key string, values ...any) IntCmder
	HMSet(ctx context.Context, key string, values ...any) BoolCmder
	HSetNX(ctx context.Context, key, field, value string) BoolCmder
	HScan(ctx context.Context, key string, cursor uint64, match string, count int64) ValueCmder[ScanResult]
	HVals(ctx context.Context, key string) StringSliceCmder
	HRandField(ctx context.Context, key string, count int) StringSliceCmder
	HRandFieldWithValues(ctx context.Context, key string, count int) ValueCmder[[]KeyValue[string]]
}

type ListBackend interface {
	BLPop(ctx context.Context, timeout time.Duration, keys ...string) StringSliceCmder
	BLMPop(ctx context.Context, timeout time.Duration, direction string, count int64, keys ...string) ValueCmder[KeyValues[string]]
	BRPop(ctx context.Context, timeout time.Duration, keys ...string) StringSliceCmder
	BRPopLPush(ctx context.Context, source, destination string, timeout time.Duration) StringCmder
	LIndex(ctx context.Context, key string, index int64) StringCmder
	LInsert(ctx context.Context, key, op, pivot, value string) IntCmder
	LInsertBefore(ctx context.Context, key, pivot, value string) IntCmder
	LInsertAfter(ctx context.Context, key, pivot, value string) IntCmder
	LLen(ctx context.Context, key string) IntCmder
	LMPop(ctx context.Context, direction string, count int64, keys ...string) ValueCmder[KeyValues[string]]
	LPop(ctx context.Context, key string) StringCmder
	LPopCount(ctx context.Context, key string, count int) StringSliceCmder
	LPos(ctx context.Context, key, value string, args LPosArgs) IntCmder
	LPosCount(ctx context.Context, key, value string, count int64, args LPosArgs) IntSliceCmder
	LPush(ctx context.Context, key string, values ...any) IntCmder
	LPushX(ctx context.Context, key string, values ...any) IntCmder
	LRange(ctx context.Context, key string, start, stop int64) StringSliceCmder
	LRem(ctx context.Context, key string, count int64, value string) IntCmder
	LSet(ctx context.Context, key string, index int64, value string) ValueCmder[string]
	LTrim(ctx context.Context, key string, start, stop int64) ValueCmder[string]
	RPop(ctx context.Context, key string) StringCmder
	RPopCount(ctx context.Context, key string, count int) StringSliceCmder
	RPopLPush(ctx context.Context, source, destination string) StringCmder
	RPush(ctx context.Context, key string, values ...any) IntCmder
	RPushX(ctx context.Context, key string, values ...any) IntCmder
	LMove(ctx context.Context, source, destination, srcpos, destpos string) StringCmder
	BLMove(ctx context.Context, source, destination, srcpos, destpos string, timeout time.Duration) StringCmder
}

type SetBackend interface {
	SAdd(ctx context.Context, key string, members ...any) IntCmder
	SCard(ctx context.Context, key string) IntCmder
	SDiff(ctx context.Context, keys ...string) StringSliceCmder
	SDiffStore(ctx context.Context, destination string, keys ...string) IntCmder
	SInter(ctx context.Context, keys ...string) StringSliceCmder
	SInterCard(ctx context.Context, limit int64, keys ...string) IntCmder
	SInterStore(ctx context.Context, destination string, keys ...string) IntCmder
	SIsMember(ctx context.Context, key, member string) BoolCmder
	SMIsMember(ctx context.Context, key string, members ...any) BoolSliceCmder
	SMembers(ctx context.Context, key string) StringSliceCmder
	SMembersMap(ctx context.Context, key string) ValueCmder[map[string]struct{}]
	SMove(ctx context.Context, source, destination, member string) BoolCmder
	SPop(ctx context.Context, key string) StringCmder
	SPopN(ctx context.Context, key string, count int64) StringSliceCmder
	SRandMember(ctx context.Context, key string) StringCmder
	SRandMemberN(ctx context.Context, key string, count int64) StringSliceCmder
	SRem(ctx context.Context, key string, members ...any) IntCmder
	SScan(ctx context.Context, key string, cursor uint64, match string, count int64) ValueCmder[ScanResult]
	SUnion(ctx context.Context, keys ...string) StringSliceCmder
	SUnionStore(ctx context.Context, destination string, keys ...string) IntCmder
}

type SortedSetBackend interface {
	BZPopMax(ctx context.Context, timeout time.Duration, keys ...string) ValueCmder[ZMemberWithKey[string]]
	BZPopMin(ctx context.Context, timeout time.Duration, keys ...string) ValueCmder[ZMemberWithKey[string]]
	BZMPop(ctx context.Context, timeout time.Duration, order string, count int64, keys ...string) ValueCmder[ZMemberSliceWithKey[string]]
	ZAdd(ctx context.Context, key string, args ZAddArgs[string]) IntCmder
	ZAddArgsIncr(ctx context.Context, key string, args ZAddArgs[string]) FloatCmder
	ZCard(ctx context.Context, key string) IntCmder
	ZCount(ctx context.Context, key, min, max string) IntCmder
	ZLexCount(ctx context.Context, key, min, max string) IntCmder
	ZIncrBy(ctx context.Context, key string, increment float64, member string) FloatCmder
	ZInter(ctx context.Context, store ZStore) StringSliceCmder
	ZInterWithScores(ctx context.Context, store ZStore) ValueCmder[[]ZMember[string]]
	ZInterCard(ctx context.Context, limit int64, keys ...string) IntCmder
	ZInterStore(ctx context.Context, destination string, store ZStore) IntCmder
	ZMPop(ctx context.Context, order string, count int64, keys ...string) ValueCmder[ZMemberSliceWithKey[string]]
	ZMScore(ctx context.Context, key string, members ...string) FloatSliceCmder
	ZPopMax(ctx context.Context, key string, count ...int64) ValueCmder[[]ZMember[string]]
	ZPopMin(ctx context.Context, key string, count ...int64) ValueCmder[[]ZMember[string]]
	ZRange(ctx context.Context, key string, start, stop int64) StringSliceCmder
	ZRangeWithScores(ctx context.Context, key string, start, stop int64) ValueCmder[[]ZMember[string]]
	ZRangeByScore(ctx context.Context, key string, opt *ZRangeBy) StringSliceCmder
	ZRangeByLex(ctx context.Context, key string, opt *ZRangeBy) StringSliceCmder
	ZRangeByScoreWithScores(ctx context.Context, key string, opt *ZRangeBy) ValueCmder[[]ZMember[string]]
	ZRangeArgs(ctx context.Context, z ZRangeArgs) StringSliceCmder
	ZRangeArgsWithScores(ctx context.Context, z ZRangeArgs) ValueCmder[[]ZMember[string]]
	ZRangeStore(ctx context.Context, dstKey string, z ZRangeArgs) IntCmder
	ZRank(ctx context.Context, key, member string) IntCmder
	ZRankWithScore(ctx context.Context, key, member string) ValueCmder[RankScore]
	ZRem(ctx context.Context, key string, members ...string) IntCmder
	ZRemRangeByRank(ctx context.Context, key string, start, stop int64) IntCmder
	ZRemRangeByScore(ctx context.Context, key, min, max string) IntCmder
	ZRemRangeByLex(ctx context.Context, key, min, max string) IntCmder
	ZRevRange(ctx context.Context, key string, start, stop int64) StringSliceCmder
	ZRevRangeWithScores(ctx context.Context, key string, start, stop int64) ValueCmder[[]ZMember[string]]
	ZRevRangeByScore(ctx context.Context, key string, opt *ZRangeBy) StringSliceCmder
	ZRevRangeByLex(ctx context.Context, key string, opt *ZRangeBy) StringSliceCmder
	ZRevRangeByScoreWithScores(ctx context.Context, key string, opt *ZRangeBy) ValueCmder[[]ZMember[string]]
	ZRevRank(ctx context.Context, key, member string) IntCmder
	ZRevRankWithScore(ctx context.Context, key, member string) ValueCmder[RankScore]
	ZScore(ctx context.Context, key, member string) FloatCmder
	ZUnionStore(ctx context.Context, dest string, store ZStore) IntCmder
	ZRandMember(ctx context.Context, key string, count int) StringSliceCmder
	ZRandMemberWithScores(ctx context.Context, key string, count int) ValueCmder[[]ZMember[string]]
	ZUnion(ctx context.Context, store ZStore) StringSliceCmder
	ZUnionWithScores(ctx context.Context, store ZStore) ValueCmder[[]ZMember[string]]
	ZDiff(ctx context.Context, keys ...string) StringSliceCmder
	ZDiffWithScores(ctx context.Context, keys ...string) ValueCmder[[]ZMember[string]]
	ZDiffStore(ctx context.Context, destination string, keys ...string) IntCmder
	ZScan(ctx context.Context, key string, cursor uint64, match string, count int64) ValueCmder[ScanResult]
}

type Backend interface {
	StringBackend
	HashBackend
	ListBackend
	SetBackend
	SortedSetBackend
}
