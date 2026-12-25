/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"fmt"
	"strings"
	"sync"

	"github.com/distroy/ldgo-base/ldcodec"
	"github.com/distroy/ldgo-base/ldconv"
)

type codecCommand[R, T any] struct {
	mu sync.Mutex

	raw    ValueCmder[R]
	encode func(T) (R, error)
	decode func(R) (T, error)

	parsed bool
	val    T
	err    error
}

func newCodecCommand[R, T any](
	raw ValueCmder[R],
	encode func(T) (R, error),
	decode func(R) (T, error),
) *codecCommand[R, T] {
	return &codecCommand[R, T]{
		raw:    raw,
		encode: encode,
		decode: decode,
	}
}

func (c *codecCommand[R, T]) Name() string {
	return c.raw.Name()
}

func (c *codecCommand[R, T]) Args() []any {
	return c.raw.Args()
}

func (c *codecCommand[R, T]) String() string {
	text := c.raw.String()
	err := c.Err()
	if err != nil && c.raw.Err() == nil {
		return text + ": " + err.Error()
	}
	return text
}

func (c *codecCommand[R, T]) SetErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.raw.SetErr(err)
	c.parsed = false
	c.err = nil
}

func (c *codecCommand[R, T]) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.parseLocked()
	return c.err
}

func (c *codecCommand[R, T]) Result() (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.parseLocked()
	if c.err != nil {
		return zero[T](), c.err
	}
	return c.val, nil
}

func (c *codecCommand[R, T]) Val() T {
	v, _ := c.Result()
	return v
}

func (c *codecCommand[R, T]) SetVal(v T) {
	c.mu.Lock()
	defer c.mu.Unlock()

	raw, err := c.encode(v)
	if err != nil {
		c.raw.SetErr(err)
		c.parsed = true
		c.val = zero[T]()
		c.err = err
		return
	}

	c.raw.SetVal(raw)
	c.parsed = true
	c.val = v
	c.err = c.raw.Err()
}

func (c *codecCommand[R, T]) parseLocked() {
	if c.parsed {
		return
	}

	c.parsed = true
	c.val = zero[T]()
	if err := c.raw.Err(); err != nil {
		c.err = err
		return
	}

	c.val, c.err = c.decode(c.raw.Val())
}

func (c *codecCommand[R, T]) Raw() ValueCmder[R] {
	return c.raw
}

type StringCmd[T any] struct {
	*codecCommand[string, T]
}

func NewStringCmd[T any](raw StringCmder, codec ldcodec.Codec[T]) *StringCmd[T] {
	return &StringCmd[T]{
		codecCommand: newCodecCommand[string, T](
			raw,
			func(v T) (string, error) {
				return encodeString(codec, v)
			},
			func(v string) (T, error) {
				return decodeString(codec, v)
			},
		),
	}
}

type SliceCmd[T any] struct {
	*codecCommand[[]any, []T]
}

func NewSliceCmd[T any](raw ValueCmder[[]any], codec ldcodec.Codec[T]) *SliceCmd[T] {
	return &SliceCmd[T]{
		codecCommand: newCodecCommand[[]any, []T](
			raw,
			func(values []T) ([]any, error) {
				return encodeSlice(codec, values)
			},
			func(values []any) ([]T, error) {
				return decodeSlice(codec, values)
			},
		),
	}
}

type TypeSliceCmd[T any] struct {
	*codecCommand[[]string, []T]
}

func NewTypeSliceCmd[T any](raw ValueCmder[[]string], codec ldcodec.Codec[T]) *TypeSliceCmd[T] {
	return &TypeSliceCmd[T]{
		codecCommand: newCodecCommand[[]string, []T](
			raw,
			func(values []T) ([]string, error) {
				return encodeSliceString(codec, values)
			},
			func(values []string) ([]T, error) {
				return decodeSliceString(codec, values)
			},
		),
	}
}

type MapStringTypeCmd[T any] struct {
	*codecCommand[map[string]string, map[string]T]
}

func NewMapStringTypeCmd[T any](raw ValueCmder[map[string]string], codec ldcodec.Codec[T]) *MapStringTypeCmd[T] {
	return &MapStringTypeCmd[T]{
		codecCommand: newCodecCommand[map[string]string, map[string]T](
			raw,
			func(values map[string]T) (map[string]string, error) {
				return encodeMap(codec, values)
			},
			func(values map[string]string) (map[string]T, error) {
				return decodeMap(codec, values)
			},
		),
	}
}

type TypeSetCmd[T comparable] struct {
	*codecCommand[map[string]struct{}, map[T]struct{}]
}

func NewTypeSetCmd[T comparable](
	raw ValueCmder[map[string]struct{}],
	codec ldcodec.Codec[T],
) *TypeSetCmd[T] {
	return &TypeSetCmd[T]{
		codecCommand: newCodecCommand[map[string]struct{}, map[T]struct{}](
			raw,
			func(values map[T]struct{}) (map[string]struct{}, error) {
				return encodeSet(codec, values)
			},
			func(values map[string]struct{}) (map[T]struct{}, error) {
				return decodeSet(codec, values)
			},
		),
	}
}

type ZMemberSliceCmd[T any] struct {
	*codecCommand[[]ZMember[string], []ZMember[T]]
}

func NewZMemberSliceCmd[T any](
	raw ValueCmder[[]ZMember[string]],
	codec ldcodec.Codec[T],
) *ZMemberSliceCmd[T] {
	return &ZMemberSliceCmd[T]{
		codecCommand: newCodecCommand[[]ZMember[string], []ZMember[T]](
			raw,
			func(values []ZMember[T]) ([]ZMember[string], error) {
				return encodeZMembers(codec, values)
			},
			func(values []ZMember[string]) ([]ZMember[T], error) {
				return decodeZMembers(codec, values)
			},
		),
	}
}

type ZMemberWithKeyCmd[T any] struct {
	*codecCommand[ZMemberWithKey[string], ZMemberWithKey[T]]
}

func NewZMemberWithKeyCmd[T any](
	raw ValueCmder[ZMemberWithKey[string]],
	codec ldcodec.Codec[T],
) *ZMemberWithKeyCmd[T] {
	return &ZMemberWithKeyCmd[T]{
		codecCommand: newCodecCommand[ZMemberWithKey[string], ZMemberWithKey[T]](
			raw,
			func(value ZMemberWithKey[T]) (ZMemberWithKey[string], error) {
				return encodeZMemberWithKey(codec, value)
			},
			func(value ZMemberWithKey[string]) (ZMemberWithKey[T], error) {
				return decodeZMemberWithKey(codec, value)
			},
		),
	}
}

type KeyValueSliceCmd[T any] struct {
	*codecCommand[[]KeyValue[string], []KeyValue[T]]
}

func NewKeyValueSliceCmd[T any](
	raw ValueCmder[[]KeyValue[string]],
	codec ldcodec.Codec[T],
) *KeyValueSliceCmd[T] {
	return &KeyValueSliceCmd[T]{
		codecCommand: newCodecCommand[[]KeyValue[string], []KeyValue[T]](
			raw,
			func(values []KeyValue[T]) ([]KeyValue[string], error) {
				return encodeKeyValueSlice(codec, values)
			},
			func(values []KeyValue[string]) ([]KeyValue[T], error) {
				return decodeKeyValueSlice(codec, values)
			},
		),
	}
}

type ZMemberSliceWithKeyCmd[T any] struct {
	command *codecCommand[ZMemberSliceWithKey[string], ZMemberSliceWithKey[T]]
}

func NewZMemberSliceWithKeyCmd[T any](
	raw ValueCmder[ZMemberSliceWithKey[string]],
	codec ldcodec.Codec[T],
) *ZMemberSliceWithKeyCmd[T] {
	return &ZMemberSliceWithKeyCmd[T]{
		command: newCodecCommand[ZMemberSliceWithKey[string], ZMemberSliceWithKey[T]](
			raw,
			func(value ZMemberSliceWithKey[T]) (ZMemberSliceWithKey[string], error) {
				return encodeZMemberSliceWithKey(codec, value)
			},
			func(value ZMemberSliceWithKey[string]) (ZMemberSliceWithKey[T], error) {
				return decodeZMemberSliceWithKey(codec, value)
			},
		),
	}
}

func (c *ZMemberSliceWithKeyCmd[T]) Name() string     { return c.command.Name() }
func (c *ZMemberSliceWithKeyCmd[T]) Args() []any      { return c.command.Args() }
func (c *ZMemberSliceWithKeyCmd[T]) String() string   { return c.command.String() }
func (c *ZMemberSliceWithKeyCmd[T]) SetErr(err error) { c.command.SetErr(err) }
func (c *ZMemberSliceWithKeyCmd[T]) Err() error       { return c.command.Err() }
func (c *ZMemberSliceWithKeyCmd[T]) Raw() ValueCmder[ZMemberSliceWithKey[string]] {
	return c.command.Raw()
}
func (c *ZMemberSliceWithKeyCmd[T]) SetVal(key string, members []ZMember[T]) {
	c.command.SetVal(ZMemberSliceWithKey[T]{
		Key:     key,
		Members: members,
	})
}
func (c *ZMemberSliceWithKeyCmd[T]) Val() (string, []ZMember[T]) {
	v, _ := c.command.Result()
	return v.Key, v.Members
}
func (c *ZMemberSliceWithKeyCmd[T]) Result() (string, []ZMember[T], error) {
	v, err := c.command.Result()
	return v.Key, v.Members, err
}

type KeyValuesCmd[T any] struct {
	command *codecCommand[KeyValues[string], KeyValues[T]]
}

func NewKeyValuesCmd[T any](
	raw ValueCmder[KeyValues[string]],
	codec ldcodec.Codec[T],
) *KeyValuesCmd[T] {
	return &KeyValuesCmd[T]{
		command: newCodecCommand[KeyValues[string], KeyValues[T]](
			raw,
			func(value KeyValues[T]) (KeyValues[string], error) {
				return encodeKeyValues(codec, value)
			},
			func(value KeyValues[string]) (KeyValues[T], error) {
				return decodeKeyValues(codec, value)
			},
		),
	}
}

func (c *KeyValuesCmd[T]) Name() string     { return c.command.Name() }
func (c *KeyValuesCmd[T]) Args() []any      { return c.command.Args() }
func (c *KeyValuesCmd[T]) String() string   { return c.command.String() }
func (c *KeyValuesCmd[T]) SetErr(err error) { c.command.SetErr(err) }
func (c *KeyValuesCmd[T]) Err() error       { return c.command.Err() }
func (c *KeyValuesCmd[T]) Raw() ValueCmder[KeyValues[string]] {
	return c.command.Raw()
}
func (c *KeyValuesCmd[T]) SetVal(key string, values []T) {
	c.command.SetVal(KeyValues[T]{
		Key:    key,
		Values: values,
	})
}
func (c *KeyValuesCmd[T]) Val() (string, []T) {
	v, _ := c.command.Result()
	return v.Key, v.Values
}
func (c *KeyValuesCmd[T]) Result() (string, []T, error) {
	v, err := c.command.Result()
	return v.Key, v.Values, err
}

func encodeSlice[T any](codec ldcodec.Codec[T], values []T) ([]any, error) {
	if values == nil {
		return nil, nil
	}

	raw := make([]any, 0, len(values))
	for _, v := range values {
		s, err := encodeString(codec, v)
		if err != nil {
			return nil, err
		}
		raw = append(raw, s)
	}
	return raw, nil
}

func decodeSlice[T any](codec ldcodec.Codec[T], values []any) ([]T, error) {
	if values == nil {
		return nil, nil
	}

	res := make([]T, 0, len(values))
	for _, v := range values {
		item, err := decodeAny(codec, v)
		if err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, nil
}

type errorCmd[V any] struct {
	name string
	args []any
	err  error
	val  V
}

func newErrorCmd[V any](name string, args []any, err error) *errorCmd[V] {
	return &errorCmd[V]{
		name: name,
		args: args,
		err:  err,
	}
}

func (c *errorCmd[V]) Name() string {
	return c.name
}

func (c *errorCmd[V]) Args() []any {
	return c.args
}

func (c *errorCmd[V]) String() string {
	args := make([]string, 0, len(c.args))
	for _, arg := range c.args {
		args = append(args, ldconv.AsString(arg))
	}

	text := strings.Join(args, " ")
	if c.err != nil {
		text += ": " + c.err.Error()
	} else if any(c.val) != nil {
		text += ": " + fmt.Sprint(c.val)
	}
	return text
}

func (c *errorCmd[V]) SetErr(err error) {
	c.err = err
}

func (c *errorCmd[V]) Err() error {
	return c.err
}

func (c *errorCmd[V]) Result() (V, error) {
	if c.err != nil {
		return zero[V](), c.err
	}
	return c.val, nil
}

func (c *errorCmd[V]) Val() V {
	v, _ := c.Result()
	return v
}

func (c *errorCmd[V]) SetVal(v V) {
	c.val = v
}

var (
	_ ValueCmder[int]                 = (*StringCmd[int])(nil)
	_ ValueCmder[[]int]               = (*SliceCmd[int])(nil)
	_ ValueCmder[[]int]               = (*TypeSliceCmd[int])(nil)
	_ ValueCmder[map[string]int]      = (*MapStringTypeCmd[int])(nil)
	_ ValueCmder[map[int]struct{}]    = (*TypeSetCmd[int])(nil)
	_ ValueCmder[[]ZMember[int]]      = (*ZMemberSliceCmd[int])(nil)
	_ ValueCmder[ZMemberWithKey[int]] = (*ZMemberWithKeyCmd[int])(nil)
	_ ValueCmder[[]KeyValue[int]]     = (*KeyValueSliceCmd[int])(nil)
	_ Cmder                           = (*ZMemberSliceWithKeyCmd[int])(nil)
	_ Cmder                           = (*KeyValuesCmd[int])(nil)
)
