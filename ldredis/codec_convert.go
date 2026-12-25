/*
 * Copyright (C) distroy
 */

package ldredis

import (
	"fmt"

	"github.com/distroy/ldgo-base/ldcodec"
	"github.com/distroy/ldgo-base/ldconv"
	"github.com/distroy/ldgo-base/lderr"
)

func zero[T any]() T {
	var v T
	return v
}

func encodeString[T any](codec ldcodec.Codec[T], v T) (string, error) {
	b, err := codec.Marshal(v)
	if err != nil {
		return "", err
	}
	return ldconv.BytesToStrUnsafe(b), nil
}

func decodeString[T any](codec ldcodec.Codec[T], s string) (T, error) {
	return decodeBytes(codec, ldconv.StrToBytesUnsafe(s))
}

func decodeBytes[T any](codec ldcodec.Codec[T], b []byte) (T, error) {
	if len(b) == 0 {
		return zero[T](), nil
	}

	v, err := codec.Unmarshal(b)
	if err != nil {
		return zero[T](), lderr.Wrap(err, lderr.ErrCacheUnmarshal)
	}
	return v, nil
}

func decodeAny[T any](codec ldcodec.Codec[T], v any) (T, error) {
	if v == nil {
		return zero[T](), nil
	}

	switch v := v.(type) {
	case []byte:
		return decodeBytes(codec, v)
	case string:
		return decodeString(codec, v)
	default:
		return zero[T](), lderr.Wrap(fmt.Errorf("ldredis codec cannot unmarshal %T", v), lderr.ErrCacheUnmarshal)
	}
}

func encodeSliceString[T any](codec ldcodec.Codec[T], values []T) ([]string, error) {
	if values == nil {
		return nil, nil
	}

	res := make([]string, 0, len(values))
	for _, v := range values {
		raw, err := encodeString(codec, v)
		if err != nil {
			return nil, err
		}
		res = append(res, raw)
	}
	return res, nil
}

func decodeSliceString[T any](codec ldcodec.Codec[T], values []string) ([]T, error) {
	if values == nil {
		return nil, nil
	}

	res := make([]T, 0, len(values))
	for _, v := range values {
		item, err := decodeString(codec, v)
		if err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, nil
}

func encodeMap[T any](codec ldcodec.Codec[T], values map[string]T) (map[string]string, error) {
	if values == nil {
		return nil, nil
	}

	res := make(map[string]string, len(values))
	for key, value := range values {
		raw, err := encodeString(codec, value)
		if err != nil {
			return nil, err
		}
		res[key] = raw
	}
	return res, nil
}

func decodeMap[T any](codec ldcodec.Codec[T], values map[string]string) (map[string]T, error) {
	if values == nil {
		return nil, nil
	}

	res := make(map[string]T, len(values))
	for key, value := range values {
		item, err := decodeString(codec, value)
		if err != nil {
			return nil, err
		}
		res[key] = item
	}
	return res, nil
}

func encodeSet[T comparable](codec ldcodec.Codec[T], values map[T]struct{}) (map[string]struct{}, error) {
	if values == nil {
		return nil, nil
	}

	res := make(map[string]struct{}, len(values))
	for value := range values {
		raw, err := encodeString(codec, value)
		if err != nil {
			return nil, err
		}
		res[raw] = struct{}{}
	}
	return res, nil
}

func decodeSet[T comparable](codec ldcodec.Codec[T], values map[string]struct{}) (map[T]struct{}, error) {
	if values == nil {
		return nil, nil
	}

	res := make(map[T]struct{}, len(values))
	for value := range values {
		item, err := decodeString(codec, value)
		if err != nil {
			return nil, err
		}
		res[item] = struct{}{}
	}
	return res, nil
}

func encodeZMembers[T any](codec ldcodec.Codec[T], members []ZMember[T]) ([]ZMember[string], error) {
	if members == nil {
		return nil, nil
	}

	res := make([]ZMember[string], 0, len(members))
	for _, member := range members {
		raw, err := encodeString(codec, member.Member)
		if err != nil {
			return nil, err
		}
		res = append(res, ZMember[string]{
			Score:  member.Score,
			Member: raw,
		})
	}
	return res, nil
}

func decodeZMembers[T any](codec ldcodec.Codec[T], members []ZMember[string]) ([]ZMember[T], error) {
	if members == nil {
		return nil, nil
	}

	res := make([]ZMember[T], 0, len(members))
	for _, member := range members {
		raw, err := decodeString(codec, member.Member)
		if err != nil {
			return nil, err
		}
		res = append(res, ZMember[T]{
			Score:  member.Score,
			Member: raw,
		})
	}
	return res, nil
}

func encodeZMemberWithKey[T any](codec ldcodec.Codec[T], member ZMemberWithKey[T]) (ZMemberWithKey[string], error) {
	raw, err := encodeString(codec, member.Member)
	if err != nil {
		return ZMemberWithKey[string]{}, err
	}
	return ZMemberWithKey[string]{
		ZMember: ZMember[string]{
			Score:  member.Score,
			Member: raw,
		},
		Key: member.Key,
	}, nil
}

func decodeZMemberWithKey[T any](codec ldcodec.Codec[T], member ZMemberWithKey[string]) (ZMemberWithKey[T], error) {
	raw, err := decodeString(codec, member.Member)
	if err != nil {
		return ZMemberWithKey[T]{}, err
	}
	return ZMemberWithKey[T]{
		ZMember: ZMember[T]{
			Score:  member.Score,
			Member: raw,
		},
		Key: member.Key,
	}, nil
}

func encodeZMemberSliceWithKey[T any](
	codec ldcodec.Codec[T],
	value ZMemberSliceWithKey[T],
) (ZMemberSliceWithKey[string], error) {
	members, err := encodeZMembers(codec, value.Members)
	if err != nil {
		return ZMemberSliceWithKey[string]{}, err
	}
	return ZMemberSliceWithKey[string]{
		Key:     value.Key,
		Members: members,
	}, nil
}

func decodeZMemberSliceWithKey[T any](
	codec ldcodec.Codec[T],
	value ZMemberSliceWithKey[string],
) (ZMemberSliceWithKey[T], error) {
	members, err := decodeZMembers(codec, value.Members)
	if err != nil {
		return ZMemberSliceWithKey[T]{}, err
	}
	return ZMemberSliceWithKey[T]{
		Key:     value.Key,
		Members: members,
	}, nil
}

func encodeKeyValues[T any](codec ldcodec.Codec[T], value KeyValues[T]) (KeyValues[string], error) {
	values, err := encodeSliceString(codec, value.Values)
	if err != nil {
		return KeyValues[string]{}, err
	}
	return KeyValues[string]{
		Key:    value.Key,
		Values: values,
	}, nil
}

func decodeKeyValues[T any](codec ldcodec.Codec[T], value KeyValues[string]) (KeyValues[T], error) {
	values, err := decodeSliceString(codec, value.Values)
	if err != nil {
		return KeyValues[T]{}, err
	}
	return KeyValues[T]{
		Key:    value.Key,
		Values: values,
	}, nil
}

func encodeKeyValueSlice[T any](codec ldcodec.Codec[T], values []KeyValue[T]) ([]KeyValue[string], error) {
	if values == nil {
		return nil, nil
	}

	res := make([]KeyValue[string], 0, len(values))
	for _, value := range values {
		raw, err := encodeString(codec, value.Value)
		if err != nil {
			return nil, err
		}
		res = append(res, KeyValue[string]{
			Key:   value.Key,
			Value: raw,
		})
	}
	return res, nil
}

func decodeKeyValueSlice[T any](codec ldcodec.Codec[T], values []KeyValue[string]) ([]KeyValue[T], error) {
	if values == nil {
		return nil, nil
	}

	res := make([]KeyValue[T], 0, len(values))
	for _, value := range values {
		raw, err := decodeString(codec, value.Value)
		if err != nil {
			return nil, err
		}
		res = append(res, KeyValue[T]{
			Key:   value.Key,
			Value: raw,
		})
	}
	return res, nil
}

func encodePairs[T any](codec ldcodec.Codec[T], pairs []Pair[T]) ([]any, error) {
	args := make([]any, 0, len(pairs)*2)
	for _, pair := range pairs {
		args = append(args, pair.First)

		value, err := encodeString(codec, pair.Second)
		if err != nil {
			return args, err
		}
		args = append(args, value)
	}
	return args, nil
}

func encodeTwo[T any](codec ldcodec.Codec[T], first, second T) (rawFirst, rawSecond string, err error) {
	rawFirst, err = encodeString(codec, first)
	if err != nil {
		return "", "", err
	}
	rawSecond, err = encodeString(codec, second)
	if err != nil {
		return "", "", err
	}
	return rawFirst, rawSecond, nil
}
