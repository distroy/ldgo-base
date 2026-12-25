/*
 * Copyright (C) distroy
 */

package ldredis_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/distroy/ldgo-base/ldcodec"
	"github.com/distroy/ldgo-base/lderr"
	"github.com/distroy/ldgo-base/ldredis"
)

var (
	errTestNotFound = errors.New("not found")
	errTestRaw      = errors.New("raw command error")
	errTestEncode   = errors.New("encode error")
)

type testCmd[V any] struct {
	name string
	args []any
	val  V
	err  error
}

func newTestCmd[V any](name string, val V, err error, args ...any) *testCmd[V] {
	return &testCmd[V]{
		name: name,
		args: append([]any{name}, args...),
		val:  val,
		err:  err,
	}
}

func (c *testCmd[V]) Name() string     { return c.name }
func (c *testCmd[V]) Args() []any      { return c.args }
func (c *testCmd[V]) SetErr(err error) { c.err = err }
func (c *testCmd[V]) Err() error       { return c.err }
func (c *testCmd[V]) Val() V           { return c.val }
func (c *testCmd[V]) SetVal(v V)       { c.val = v }
func (c *testCmd[V]) Result() (V, error) {
	if c.err != nil {
		var zero V
		return zero, c.err
	}
	return c.val, nil
}
func (c *testCmd[V]) String() string {
	args := make([]string, 0, len(c.args))
	for _, arg := range c.args {
		args = append(args, fmt.Sprint(arg))
	}
	text := strings.Join(args, " ")
	if c.err != nil {
		text += ": " + c.err.Error()
	}
	return text
}

type memoryBackend struct {
	ldredis.StringBackend
	ldredis.HashBackend
	ldredis.ListBackend
	ldredis.SetBackend
	ldredis.SortedSetBackend

	data        map[string]string
	expirations map[string]time.Duration
	msetCalls   int
}

func newMemoryBackend() *memoryBackend {
	return &memoryBackend{
		data:        make(map[string]string),
		expirations: make(map[string]time.Duration),
	}
}

func (b *memoryBackend) Get(ctx context.Context, key string) ldredis.StringCmder {
	value, ok := b.data[key]
	if !ok {
		return newTestCmd("get", "", errTestNotFound, key)
	}
	return newTestCmd("get", value, nil, key)
}

func (b *memoryBackend) GetSet(ctx context.Context, key string, value string) ldredis.StringCmder {
	old, ok := b.data[key]
	b.data[key] = value
	if !ok {
		return newTestCmd("getset", "", errTestNotFound, key, value)
	}
	return newTestCmd("getset", old, nil, key, value)
}

func (b *memoryBackend) Set(ctx context.Context, key string, value string, expiration time.Duration) ldredis.ValueCmder[string] {
	b.data[key] = value
	b.expirations[key] = expiration
	return newTestCmd("set", "OK", nil, key, value)
}

func (b *memoryBackend) SetEx(ctx context.Context, key string, value string, expiration time.Duration) ldredis.ValueCmder[string] {
	b.data[key] = value
	b.expirations[key] = expiration
	return newTestCmd("setex", "OK", nil, key, value)
}

func (b *memoryBackend) SetNX(ctx context.Context, key string, value string, expiration time.Duration) ldredis.BoolCmder {
	if _, ok := b.data[key]; ok {
		return newTestCmd("setnx", false, nil, key, value)
	}
	b.data[key] = value
	b.expirations[key] = expiration
	return newTestCmd("setnx", true, nil, key, value)
}

func (b *memoryBackend) SetXX(ctx context.Context, key string, value string, expiration time.Duration) ldredis.BoolCmder {
	if _, ok := b.data[key]; !ok {
		return newTestCmd("setxx", false, nil, key, value)
	}
	b.data[key] = value
	b.expirations[key] = expiration
	return newTestCmd("setxx", true, nil, key, value)
}

func (b *memoryBackend) MGet(ctx context.Context, keys ...string) ldredis.ValueCmder[[]any] {
	values := make([]any, 0, len(keys))
	for _, key := range keys {
		value, ok := b.data[key]
		if !ok {
			values = append(values, nil)
			continue
		}
		values = append(values, value)
	}
	return newTestCmd[[]any]("mget", values, nil, keys)
}

func (b *memoryBackend) MSet(ctx context.Context, values ...any) ldredis.ValueCmder[string] {
	b.msetCalls++
	b.setPairs(values)
	return newTestCmd("mset", "OK", nil, values)
}

func (b *memoryBackend) MSetNX(ctx context.Context, values ...any) ldredis.BoolCmder {
	for i := 0; i+1 < len(values); i += 2 {
		key, _ := values[i].(string)
		if _, ok := b.data[key]; ok {
			return newTestCmd("msetnx", false, nil, values)
		}
	}
	b.setPairs(values)
	return newTestCmd("msetnx", true, nil, values)
}

func (b *memoryBackend) setPairs(values []any) {
	for i := 0; i+1 < len(values); i += 2 {
		key, _ := values[i].(string)
		value, _ := values[i+1].(string)
		b.data[key] = value
	}
}

type rejectNegativeCodec struct{}

func (c rejectNegativeCodec) Marshal(v int) ([]byte, error) {
	if v < 0 {
		return nil, errTestEncode
	}
	return ldcodec.Json[int]().Marshal(v)
}

func (c rejectNegativeCodec) Unmarshal(b []byte) (int, error) {
	return ldcodec.Json[int]().Unmarshal(b)
}

func TestRedis_String(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	codec := ldcodec.Json[int]()
	client := ldredis.New[int](backend, codec)

	if got := client.Codec(); got != codec {
		t.Fatal("Codec should return the configured codec")
	}
	if got := client.Backend(); got.(*memoryBackend) != backend {
		t.Fatal("Backend should return the configured backend")
	}

	set := client.Set(ctx, "key", 100, 5*time.Second)
	if err := set.Err(); err != nil {
		t.Fatalf("set failed: %v", err)
	}
	if got := backend.data["key"]; got != "100" {
		t.Fatalf("unexpected raw value: %q", got)
	}
	if got := backend.expirations["key"]; got != 5*time.Second {
		t.Fatalf("unexpected expiration: %v", got)
	}

	get := client.Get(ctx, "key")
	if err := get.Err(); err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got := get.Val(); got != 100 {
		t.Fatalf("unexpected value: %d", got)
	}

	if ok := client.SetNX(ctx, "key", 200, 0).Val(); ok {
		t.Fatal("SetNX should fail for an existing key")
	}
	if ok := client.SetXX(ctx, "key", 200, 0).Val(); !ok {
		t.Fatal("SetXX should succeed for an existing key")
	}

	old := client.GetSet(ctx, "key", 300)
	if err := old.Err(); err != nil {
		t.Fatalf("getset failed: %v", err)
	}
	if got := old.Val(); got != 200 {
		t.Fatalf("unexpected getset value: %d", got)
	}

	setEx := client.SetEx(ctx, "expire-key", 400, time.Minute)
	if err := setEx.Err(); err != nil {
		t.Fatalf("setex failed: %v", err)
	}
	if got := backend.expirations["expire-key"]; got != time.Minute {
		t.Fatalf("unexpected setex expiration: %v", got)
	}
}

func TestRedis_Batch(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	client := ldredis.New(backend, ldcodec.Json[*int]())

	mset := client.MSet(ctx, "a", intPtr(1))
	if err := mset.Err(); err != nil {
		t.Fatalf("mset failed: %v", err)
	}

	msetPairs := client.MSetPairs(ctx,
		ldredis.Pair[*int]{First: "b", Second: intPtr(2)},
		ldredis.Pair[*int]{First: "c", Second: intPtr(3)},
	)
	if err := msetPairs.Err(); err != nil {
		t.Fatalf("mset pairs failed: %v", err)
	}

	msetMap := client.MSetMap(ctx, map[string]*int{
		"d": intPtr(4),
		"e": intPtr(5),
	})
	if err := msetMap.Err(); err != nil {
		t.Fatalf("mset map failed: %v", err)
	}

	get := client.MGet(ctx, "a", "b", "missing", "e")
	if err := get.Err(); err != nil {
		t.Fatalf("mget failed: %v", err)
	}

	want := []*int{intPtr(1), intPtr(2), nil, intPtr(5)}
	if got := get.Val(); !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected mget value: got %#v, want %#v", got, want)
	}

	msetNX := client.MSetNX(ctx, "a", intPtr(10))
	if err := msetNX.Err(); err != nil {
		t.Fatalf("msetnx failed: %v", err)
	}
	if msetNX.Val() {
		t.Fatal("MSetNX should fail when a key exists")
	}

	msetNXPairs := client.MSetNXPairs(ctx,
		ldredis.Pair[*int]{First: "f", Second: intPtr(6)},
		ldredis.Pair[*int]{First: "g", Second: intPtr(7)},
	)
	if err := msetNXPairs.Err(); err != nil {
		t.Fatalf("msetnx pairs failed: %v", err)
	}
	if !msetNXPairs.Val() {
		t.Fatal("MSetNX should succeed when all keys are absent")
	}
	if got := backend.data["g"]; got != "7" {
		t.Fatalf("unexpected msetnx value: %q", got)
	}
}

func TestRedis_EncodeFailure(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	client := ldredis.New(backend, rejectNegativeCodec{})

	for name, cmd := range map[string]ldredis.Cmder{
		"set":       client.Set(ctx, "key", -1, 0),
		"setex":     client.SetEx(ctx, "key", -1, time.Second),
		"setnx":     client.SetNX(ctx, "key", -1, 0),
		"setxx":     client.SetXX(ctx, "key", -1, 0),
		"mset":      client.MSet(ctx, "key", -1),
		"msetnx":    client.MSetNX(ctx, "key", -1),
		"msetpairs": client.MSetPairs(ctx, ldredis.Pair[int]{First: "a", Second: 1}, ldredis.Pair[int]{First: "b", Second: -1}),
	} {
		if err := cmd.Err(); !errors.Is(err, errTestEncode) {
			t.Fatalf("%s should return encode error, got %v", name, err)
		}
	}

	getSet := client.GetSet(ctx, "key", -1)
	if err := getSet.Err(); !errors.Is(err, errTestEncode) {
		t.Fatalf("getset should return encode error, got %v", err)
	}
	if len(backend.data) != 0 {
		t.Fatalf("encode failures must not write to backend: %#v", backend.data)
	}
	if backend.msetCalls != 0 {
		t.Fatalf("encode failures must not call backend MSet, calls: %d", backend.msetCalls)
	}
}

func TestRedis_RawErrorAndEmptyValue(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	client := ldredis.New(backend, ldcodec.Json[int]())

	get := client.Get(ctx, "missing")
	if err := get.Err(); !errors.Is(err, errTestNotFound) {
		t.Fatalf("raw command error should be preserved, got %v", err)
	}
	if got := get.Val(); got != 0 {
		t.Fatalf("failed command should return zero value, got %d", got)
	}

	backend.data["empty"] = ""
	empty := client.Get(ctx, "empty")
	if err := empty.Err(); err != nil {
		t.Fatalf("empty value should decode to zero without error, got %v", err)
	}
	if got := empty.Val(); got != 0 {
		t.Fatalf("empty value should decode to zero, got %d", got)
	}
}

func TestRedis_UnmarshalFailure(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	backend.data["invalid"] = "{"
	client := ldredis.New(backend, ldcodec.Json[int]())

	cmd := client.Get(ctx, "invalid")
	err := cmd.Err()
	if !lderr.Is(err, lderr.ErrCacheUnmarshal) {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}
	if got := cmd.Val(); got != 0 {
		t.Fatalf("failed command should return zero value, got %d", got)
	}
	if !strings.Contains(cmd.String(), err.Error()) {
		t.Fatalf("command string should contain decode error: %q", cmd.String())
	}

	backend.data["bad-item"] = "invalid"
	slice := client.MGet(ctx, "bad-item")
	if err := slice.Err(); !lderr.Is(err, lderr.ErrCacheUnmarshal) {
		t.Fatalf("unexpected slice unmarshal error: %v", err)
	}
}

func TestCodecCommand_SetValAndSetErr(t *testing.T) {
	raw := newTestCmd("get", "1", nil)
	cmd := ldredis.NewStringCmd[int](raw, ldcodec.Json[int]())

	cmd.SetVal(2)
	if got := cmd.Val(); got != 2 {
		t.Fatalf("unexpected typed value: %d", got)
	}
	if got := raw.Val(); got != "2" {
		t.Fatalf("unexpected raw value: %q", got)
	}

	cmd.SetErr(errTestRaw)
	if err := cmd.Err(); !errors.Is(err, errTestRaw) {
		t.Fatalf("unexpected command error: %v", err)
	}

	bad := ldredis.NewStringCmd[int](newTestCmd("get", "{", nil), ldcodec.Json[int]())
	if err := bad.Err(); !lderr.Is(err, lderr.ErrCacheUnmarshal) {
		t.Fatalf("unexpected decode error: %v", err)
	}
}

func TestRedis_NullValue(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	client := ldredis.New(backend, ldcodec.Json[*int]())

	set := client.Set(ctx, "nil", nil, 0)
	if err := set.Err(); err != nil {
		t.Fatalf("set nil failed: %v", err)
	}
	if got := backend.data["nil"]; got != "" {
		t.Fatalf("null should be stored as empty value, got %q", got)
	}

	get := client.Get(ctx, "nil")
	if err := get.Err(); err != nil {
		t.Fatalf("get nil failed: %v", err)
	}
	if got := get.Val(); got != nil {
		t.Fatalf("null should decode to nil, got %#v", got)
	}
}

func intPtr(v int) *int {
	return &v
}
