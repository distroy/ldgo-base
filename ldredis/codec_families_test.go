/*
 * Copyright (C) distroy
 */

package ldredis_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/distroy/ldgo-base/ldcodec"
	"github.com/distroy/ldgo-base/ldredis"
)

type familyBackend struct {
	ldredis.StringBackend
	ldredis.HashBackend
	ldredis.ListBackend
	ldredis.SetBackend
	ldredis.SortedSetBackend

	hashValues     []any
	listValues     []any
	setValues      []any
	zaddArgs       ldredis.ZAddArgs[string]
	zincrMember    string
	zscoreMember   string
	zrankMember    string
	lnsertPivot    string
	lnsertValue    string
	lsetValue      string
	hashCalls      int
	listCalls      int
	setCalls       int
	sortedSetCalls int
}

func (b *familyBackend) HGet(ctx context.Context, key, field string) ldredis.StringCmder {
	b.hashCalls++
	return newTestCmd("hget", "10", nil, key, field)
}

func (b *familyBackend) HGetAll(ctx context.Context, key string) ldredis.ValueCmder[map[string]string] {
	b.hashCalls++
	return newTestCmd("hgetall", map[string]string{"a": "1", "b": "2"}, nil, key)
}

func (b *familyBackend) HMGet(ctx context.Context, key string, fields ...string) ldredis.ValueCmder[[]any] {
	b.hashCalls++
	return newTestCmd("hmget", []any{"3", nil}, nil, key)
}

func (b *familyBackend) HSet(ctx context.Context, key string, values ...any) ldredis.IntCmder {
	b.hashCalls++
	b.hashValues = values
	return newTestCmd("hset", int64(1), nil, key)
}

func (b *familyBackend) HVals(ctx context.Context, key string) ldredis.StringSliceCmder {
	b.hashCalls++
	return newTestCmd("hvals", []string{"4", "5"}, nil, key)
}

func (b *familyBackend) HScan(
	ctx context.Context,
	key string,
	cursor uint64,
	match string,
	count int64,
) ldredis.ValueCmder[ldredis.ScanResult] {
	b.hashCalls++
	return newTestCmd("hscan", ldredis.ScanResult{Keys: []string{"f1"}, Cursor: 9}, nil, key)
}

func (b *familyBackend) HRandFieldWithValues(
	ctx context.Context,
	key string,
	count int,
) ldredis.ValueCmder[[]ldredis.KeyValue[string]] {
	b.hashCalls++
	return newTestCmd("hrandfield", []ldredis.KeyValue[string]{
		{Key: "f", Value: "6"},
	}, nil, key, count)
}

func (b *familyBackend) LPush(ctx context.Context, key string, values ...any) ldredis.IntCmder {
	b.listCalls++
	b.listValues = values
	return newTestCmd("lpush", int64(len(values)), nil, key)
}

func (b *familyBackend) RPush(ctx context.Context, key string, values ...any) ldredis.IntCmder {
	b.listCalls++
	b.listValues = values
	return newTestCmd("rpush", int64(len(values)), nil, key)
}

func (b *familyBackend) LRange(ctx context.Context, key string, start, stop int64) ldredis.StringSliceCmder {
	b.listCalls++
	return newTestCmd("lrange", []string{"1", "2"}, nil, key, start, stop)
}

func (b *familyBackend) LPop(ctx context.Context, key string) ldredis.StringCmder {
	b.listCalls++
	return newTestCmd("lpop", "3", nil, key)
}

func (b *familyBackend) BLPop(
	ctx context.Context,
	timeout time.Duration,
	keys ...string,
) ldredis.StringSliceCmder {
	b.listCalls++
	return newTestCmd("blpop", []string{"4"}, nil, keys)
}

func (b *familyBackend) LPopCount(ctx context.Context, key string, count int) ldredis.StringSliceCmder {
	b.listCalls++
	return newTestCmd("lpop", []string{"5", "6"}, nil, key, count)
}

func (b *familyBackend) BLMPop(
	ctx context.Context,
	timeout time.Duration,
	direction string,
	count int64,
	keys ...string,
) ldredis.ValueCmder[ldredis.KeyValues[string]] {
	b.listCalls++
	return newTestCmd("blmpop", ldredis.KeyValues[string]{
		Key:    "list",
		Values: []string{"7"},
	}, nil, keys)
}

func (b *familyBackend) LInsertBefore(
	ctx context.Context,
	key, pivot, value string,
) ldredis.IntCmder {
	b.listCalls++
	b.lnsertPivot = pivot
	b.lnsertValue = value
	return newTestCmd("linsert", int64(2), nil, key)
}

func (b *familyBackend) LSet(
	ctx context.Context,
	key string,
	index int64,
	value string,
) ldredis.ValueCmder[string] {
	b.listCalls++
	b.lsetValue = value
	return newTestCmd("lset", "OK", nil, key, index)
}

func (b *familyBackend) SAdd(ctx context.Context, key string, members ...any) ldredis.IntCmder {
	b.setCalls++
	b.setValues = members
	return newTestCmd("sadd", int64(len(members)), nil, key)
}

func (b *familyBackend) SMembers(ctx context.Context, key string) ldredis.StringSliceCmder {
	b.setCalls++
	return newTestCmd("smembers", []string{"1", "2"}, nil, key)
}

func (b *familyBackend) SMembersMap(
	ctx context.Context,
	key string,
) ldredis.ValueCmder[map[string]struct{}] {
	b.setCalls++
	return newTestCmd("smembers", map[string]struct{}{"3": {}}, nil, key)
}

func (b *familyBackend) SIsMember(ctx context.Context, key, member string) ldredis.BoolCmder {
	b.setCalls++
	b.setValues = []any{member}
	return newTestCmd("sismember", true, nil, key)
}

func (b *familyBackend) SPop(ctx context.Context, key string) ldredis.StringCmder {
	b.setCalls++
	return newTestCmd("spop", "4", nil, key)
}

func (b *familyBackend) SMIsMember(
	ctx context.Context,
	key string,
	members ...any,
) ldredis.BoolSliceCmder {
	b.setCalls++
	b.setValues = members
	return newTestCmd("smismember", []bool{true, false}, nil, key)
}

func (b *familyBackend) ZAdd(
	ctx context.Context,
	key string,
	args ldredis.ZAddArgs[string],
) ldredis.IntCmder {
	b.sortedSetCalls++
	b.zaddArgs = args
	return newTestCmd("zadd", int64(len(args.Members)), nil, key)
}

func (b *familyBackend) ZAddArgsIncr(
	ctx context.Context,
	key string,
	args ldredis.ZAddArgs[string],
) ldredis.FloatCmder {
	b.sortedSetCalls++
	b.zaddArgs = args
	return newTestCmd("zadd", float64(12), nil, key)
}

func (b *familyBackend) ZRange(
	ctx context.Context,
	key string,
	start, stop int64,
) ldredis.StringSliceCmder {
	b.sortedSetCalls++
	return newTestCmd("zrange", []string{"1", "2"}, nil, key, start, stop)
}

func (b *familyBackend) ZRangeWithScores(
	ctx context.Context,
	key string,
	start, stop int64,
) ldredis.ValueCmder[[]ldredis.ZMember[string]] {
	b.sortedSetCalls++
	return newTestCmd("zrange", []ldredis.ZMember[string]{
		{Score: 1, Member: "1"},
		{Score: 2, Member: "2"},
	}, nil, key, start, stop)
}

func (b *familyBackend) ZPopMax(
	ctx context.Context,
	key string,
	count ...int64,
) ldredis.ValueCmder[[]ldredis.ZMember[string]] {
	b.sortedSetCalls++
	return newTestCmd("zpopmax", []ldredis.ZMember[string]{
		{Score: 3, Member: "3"},
	}, nil, key)
}

func (b *familyBackend) BZPopMax(
	ctx context.Context,
	timeout time.Duration,
	keys ...string,
) ldredis.ValueCmder[ldredis.ZMemberWithKey[string]] {
	b.sortedSetCalls++
	return newTestCmd("bzpopmax", ldredis.ZMemberWithKey[string]{
		ZMember: ldredis.ZMember[string]{Score: 4, Member: "4"},
		Key:     "zset",
	}, nil, keys)
}

func (b *familyBackend) ZMPop(
	ctx context.Context,
	order string,
	count int64,
	keys ...string,
) ldredis.ValueCmder[ldredis.ZMemberSliceWithKey[string]] {
	b.sortedSetCalls++
	return newTestCmd("zmpop", ldredis.ZMemberSliceWithKey[string]{
		Key: "zset",
		Members: []ldredis.ZMember[string]{
			{Score: 5, Member: "5"},
		},
	}, nil, keys)
}

func (b *familyBackend) ZIncrBy(
	ctx context.Context,
	key string,
	increment float64,
	member string,
) ldredis.FloatCmder {
	b.sortedSetCalls++
	b.zincrMember = member
	return newTestCmd("zincrby", float64(6), nil, key, increment)
}

func (b *familyBackend) ZRank(ctx context.Context, key, member string) ldredis.IntCmder {
	b.sortedSetCalls++
	b.zrankMember = member
	return newTestCmd("zrank", int64(1), nil, key)
}

func (b *familyBackend) ZRankWithScore(
	ctx context.Context,
	key, member string,
) ldredis.ValueCmder[ldredis.RankScore] {
	b.sortedSetCalls++
	b.zrankMember = member
	return newTestCmd("zrank", ldredis.RankScore{Rank: 2, Score: 7.5}, nil, key)
}

func (b *familyBackend) ZScore(ctx context.Context, key, member string) ldredis.FloatCmder {
	b.sortedSetCalls++
	b.zscoreMember = member
	return newTestCmd("zscore", float64(8), nil, key)
}

func (b *familyBackend) ZMScore(
	ctx context.Context,
	key string,
	members ...string,
) ldredis.FloatSliceCmder {
	b.sortedSetCalls++
	return newTestCmd("zmscore", []float64{9, 10}, nil, key)
}

func (b *familyBackend) ZUnion(
	ctx context.Context,
	store ldredis.ZStore,
) ldredis.StringSliceCmder {
	b.sortedSetCalls++
	return newTestCmd("zunion", []string{"11"}, nil, store)
}

func TestRedis_HashCodec(t *testing.T) {
	ctx := context.Background()
	backend := &familyBackend{}
	client := ldredis.New[int](backend, ldcodec.Json[int]())

	if got := client.HGet(ctx, "hash", "field").Val(); got != 10 {
		t.Fatalf("unexpected hget value: %d", got)
	}

	if err := client.HSet(ctx, "hash", "field", 11).Err(); err != nil {
		t.Fatalf("hset failed: %v", err)
	}
	if want := []any{"field", "11"}; !reflect.DeepEqual(backend.hashValues, want) {
		t.Fatalf("unexpected hset values: got %#v, want %#v", backend.hashValues, want)
	}

	if err := client.HSetPairs(ctx, "hash",
		ldredis.Pair[int]{First: "a", Second: 1},
		ldredis.Pair[int]{First: "b", Second: 2},
	).Err(); err != nil {
		t.Fatalf("hset pairs failed: %v", err)
	}
	if want := []any{"a", "1", "b", "2"}; !reflect.DeepEqual(backend.hashValues, want) {
		t.Fatalf("unexpected hset pairs: got %#v, want %#v", backend.hashValues, want)
	}

	wantMap := map[string]int{"a": 1, "b": 2}
	if got := client.HGetAll(ctx, "hash").Val(); !reflect.DeepEqual(got, wantMap) {
		t.Fatalf("unexpected hgetall value: got %#v, want %#v", got, wantMap)
	}
	if got := client.HMGet(ctx, "hash", "a", "missing").Val(); !reflect.DeepEqual(got, []int{3, 0}) {
		t.Fatalf("unexpected hmget value: %#v", got)
	}
	if got := client.HVals(ctx, "hash").Val(); !reflect.DeepEqual(got, []int{4, 5}) {
		t.Fatalf("unexpected hvals value: %#v", got)
	}

	wantValues := []ldredis.KeyValue[int]{{Key: "f", Value: 6}}
	if got := client.HRandFieldWithValues(ctx, "hash", 1).Val(); !reflect.DeepEqual(got, wantValues) {
		t.Fatalf("unexpected hrandfield values: got %#v, want %#v", got, wantValues)
	}

	scan := client.HScan(ctx, "hash", 0, "*", 10)
	if err := scan.Err(); err != nil {
		t.Fatalf("hscan failed: %v", err)
	}
	if got := scan.Val().Cursor; got != 9 {
		t.Fatalf("unexpected hscan cursor: %d", got)
	}
}

func TestRedis_ListCodec(t *testing.T) {
	ctx := context.Background()
	backend := &familyBackend{}
	client := ldredis.New[int](backend, ldcodec.Json[int]())

	if err := client.LPush(ctx, "list", 1, 2).Err(); err != nil {
		t.Fatalf("lpush failed: %v", err)
	}
	if want := []any{"1", "2"}; !reflect.DeepEqual(backend.listValues, want) {
		t.Fatalf("unexpected lpush values: got %#v, want %#v", backend.listValues, want)
	}
	if got := client.LRange(ctx, "list", 0, -1).Val(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("unexpected lrange value: %#v", got)
	}
	if got := client.LPop(ctx, "list").Val(); got != 3 {
		t.Fatalf("unexpected lpop value: %d", got)
	}
	if got := client.BLPop(ctx, time.Second, "list").Val(); !reflect.DeepEqual(got, []int{4}) {
		t.Fatalf("unexpected blpop value: %#v", got)
	}
	if err := client.LInsertBefore(ctx, "list", 1, 2).Err(); err != nil {
		t.Fatalf("linsert failed: %v", err)
	}
	if backend.lnsertPivot != "1" || backend.lnsertValue != "2" {
		t.Fatalf("unexpected linsert args: pivot=%q value=%q", backend.lnsertPivot, backend.lnsertValue)
	}
	if got := client.LPopCount(ctx, "list", 2).Val(); !reflect.DeepEqual(got, []string{"5", "6"}) {
		t.Fatalf("lpop count should keep raw strings: %#v", got)
	}
	if got := client.BLMPop(ctx, time.Second, "left", 1, "list").Val(); got.Key != "list" ||
		!reflect.DeepEqual(got.Values, []string{"7"}) {
		t.Fatalf("unexpected blmpop value: %#v", got)
	}
	if err := client.LSet(ctx, "list", 0, 5).Err(); err != nil {
		t.Fatalf("lset failed: %v", err)
	}
	if backend.lsetValue != "5" {
		t.Fatalf("unexpected lset value: %q", backend.lsetValue)
	}
}

func TestRedis_SetCodec(t *testing.T) {
	ctx := context.Background()
	backend := &familyBackend{}
	client := ldredis.New[int](backend, ldcodec.Json[int]())

	if err := client.SAdd(ctx, "set", 1, 2).Err(); err != nil {
		t.Fatalf("sadd failed: %v", err)
	}
	if want := []any{"1", "2"}; !reflect.DeepEqual(backend.setValues, want) {
		t.Fatalf("unexpected sadd values: got %#v, want %#v", backend.setValues, want)
	}
	if got := client.SMembers(ctx, "set").Val(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("unexpected smembers value: %#v", got)
	}
	if got := client.SMembersMap(ctx, "set").Val(); !reflect.DeepEqual(got, map[int]struct{}{3: {}}) {
		t.Fatalf("unexpected smembers map: %#v", got)
	}
	if ok := client.SIsMember(ctx, "set", 3).Val(); !ok || !reflect.DeepEqual(backend.setValues, []any{"3"}) {
		t.Fatalf("unexpected sismember result: ok=%v values=%#v", ok, backend.setValues)
	}
	if got := client.SPop(ctx, "set").Val(); got != 4 {
		t.Fatalf("unexpected spop value: %d", got)
	}
	if err := client.SMIsMember(ctx, "set", 1, 2).Err(); err != nil {
		t.Fatalf("smismember failed: %v", err)
	}
	if !reflect.DeepEqual(backend.setValues, []any{"1", "2"}) {
		t.Fatalf("unexpected smismember values: %#v", backend.setValues)
	}
}

func TestRedis_SortedSetCodec(t *testing.T) {
	backend := &familyBackend{}
	client := ldredis.New[int](backend, ldcodec.Json[int]())

	testSortedSetAddCodec(t, backend, client)
	testSortedSetReadCodec(t, backend, client)
	testSortedSetRankCodec(t, backend, client)
}

func testSortedSetAddCodec(
	t *testing.T,
	backend *familyBackend,
	client *ldredis.Redis[int],
) {
	ctx := context.Background()

	if err := client.ZAdd(ctx, "zset",
		ldredis.ZMember[int]{Score: 1, Member: 1},
		ldredis.ZMember[int]{Score: 2, Member: 2},
	).Err(); err != nil {
		t.Fatalf("zadd failed: %v", err)
	}
	wantMembers := []ldredis.ZMember[string]{
		{Score: 1, Member: "1"},
		{Score: 2, Member: "2"},
	}
	if !reflect.DeepEqual(backend.zaddArgs.Members, wantMembers) {
		t.Fatalf("unexpected zadd members: got %#v, want %#v", backend.zaddArgs.Members, wantMembers)
	}

	if err := client.ZAddLT(ctx, "zset", ldredis.ZMember[int]{Score: 3, Member: 3}).Err(); err != nil {
		t.Fatalf("zadd lt failed: %v", err)
	}
	if !backend.zaddArgs.LT {
		t.Fatal("ZAddLT should set LT flag")
	}

	if got := client.ZAddArgsIncr(ctx, "zset", ldredis.ZAddArgs[int]{
		Members: []ldredis.ZMember[int]{{Score: 1, Member: 4}},
	}).Val(); got != 12 {
		t.Fatalf("unexpected zincr result: %v", got)
	}
}

func testSortedSetReadCodec(
	t *testing.T,
	backend *familyBackend,
	client *ldredis.Redis[int],
) {
	ctx := context.Background()

	if got := client.ZRange(ctx, "zset", 0, -1).Val(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("unexpected zrange value: %#v", got)
	}
	wantZMembers := []ldredis.ZMember[int]{
		{Score: 1, Member: 1},
		{Score: 2, Member: 2},
	}
	if got := client.ZRangeWithScores(ctx, "zset", 0, -1).Val(); !reflect.DeepEqual(got, wantZMembers) {
		t.Fatalf("unexpected zrange with scores: got %#v, want %#v", got, wantZMembers)
	}
	if got := client.ZPopMax(ctx, "zset").Val(); !reflect.DeepEqual(got, []ldredis.ZMember[int]{{Score: 3, Member: 3}}) {
		t.Fatalf("unexpected zpopmax value: %#v", got)
	}

	bzpop := client.BZPopMax(ctx, time.Second, "zset")
	if got := bzpop.Val(); got.Key != "zset" || got.Member != 4 || got.Score != 4 {
		t.Fatalf("unexpected bzpopmax value: %#v", got)
	}

	zmpop := client.ZMPop(ctx, "max", 1, "zset")
	key, members := zmpop.Val()
	if key != "zset" || !reflect.DeepEqual(members, []ldredis.ZMember[int]{{Score: 5, Member: 5}}) {
		t.Fatalf("unexpected zmpop value: key=%q members=%#v", key, members)
	}
}

func testSortedSetRankCodec(
	t *testing.T,
	backend *familyBackend,
	client *ldredis.Redis[int],
) {
	ctx := context.Background()

	if got := client.ZIncrBy(ctx, "zset", 1, 6).Val(); got != 6 {
		t.Fatalf("unexpected zincrby value: %v", got)
	}
	if backend.zincrMember != "6" {
		t.Fatalf("unexpected zincrby member: %q", backend.zincrMember)
	}

	if got := client.ZRank(ctx, "zset", 7).Val(); got != 1 || backend.zrankMember != "7" {
		t.Fatalf("unexpected zrank result: rank=%d member=%q", got, backend.zrankMember)
	}
	if got := client.ZRankWithScore(ctx, "zset", 8).Val(); got.Rank != 2 || got.Score != 7.5 {
		t.Fatalf("unexpected zrank with score: %#v", got)
	}
	if got := client.ZScore(ctx, "zset", 9).Val(); got != 8 || backend.zscoreMember != "9" {
		t.Fatalf("unexpected zscore result: score=%v member=%q", got, backend.zscoreMember)
	}
	if got := client.ZMScore(ctx, "zset", 1, 2).Val(); !reflect.DeepEqual(got, []float64{9, 10}) {
		t.Fatalf("unexpected zmscore result: %#v", got)
	}
	if got := client.ZUnion(ctx, ldredis.ZStore{Keys: []string{"a", "b"}}).Val(); !reflect.DeepEqual(got, []int{11}) {
		t.Fatalf("unexpected zunion result: %#v", got)
	}
}

func TestRedis_OtherFamilyEncodeFailure(t *testing.T) {
	ctx := context.Background()
	backend := &familyBackend{}
	client := ldredis.New[int](backend, rejectNegativeCodec{})

	commands := map[string]ldredis.Cmder{
		"hset":    client.HSet(ctx, "hash", "field", -1),
		"linsert": client.LInsertBefore(ctx, "list", -1, 1),
		"lset":    client.LSet(ctx, "list", 0, -1),
		"sadd":    client.SAdd(ctx, "set", -1),
		"zadd":    client.ZAdd(ctx, "zset", ldredis.ZMember[int]{Score: 1, Member: -1}),
		"zincrby": client.ZIncrBy(ctx, "zset", 1, -1),
		"zrank":   client.ZRank(ctx, "zset", -1),
		"zscore":  client.ZScore(ctx, "zset", -1),
		"zmscore": client.ZMScore(ctx, "zset", -1),
	}

	for name, cmd := range commands {
		if err := cmd.Err(); !errors.Is(err, errTestEncode) {
			t.Fatalf("%s should return encode error, got %v", name, err)
		}
	}

	if backend.hashCalls != 0 || backend.listCalls != 0 || backend.setCalls != 0 || backend.sortedSetCalls != 0 {
		t.Fatalf(
			"encode failures must not call backend: hash=%d list=%d set=%d sortedset=%d",
			backend.hashCalls,
			backend.listCalls,
			backend.setCalls,
			backend.sortedSetCalls,
		)
	}
}
