/*
 * Copyright (C) distroy
 */

package ldredis

import "time"

type Pair[T any] struct {
	First  string
	Second T
}

type SetArgs struct {
	Mode     string
	TTL      time.Duration
	ExpireAt time.Time
	Get      bool
	KeepTTL  bool
}

type LPosArgs struct {
	Rank   int64
	MaxLen int64
}

type ZMember[T any] struct {
	Score  float64
	Member T
}

type ZMemberWithKey[T any] struct {
	ZMember[T]
	Key string
}

type ZMemberSliceWithKey[T any] struct {
	Key     string
	Members []ZMember[T]
}

type ZAddArgs[T any] struct {
	NX      bool
	XX      bool
	LT      bool
	GT      bool
	Ch      bool
	Members []ZMember[T]
}

type ZStore struct {
	Keys      []string
	Weights   []float64
	Aggregate string
}

type ZRangeArgs struct {
	Key     string
	Start   any
	Stop    any
	ByScore bool
	ByLex   bool
	Rev     bool
	Offset  int64
	Count   int64
}

type ZRangeBy struct {
	Min    string
	Max    string
	Offset int64
	Count  int64
}

type KeyValue[T any] struct {
	Key   string
	Value T
}

type KeyValues[T any] struct {
	Key    string
	Values []T
}

type RankScore struct {
	Rank  int64
	Score float64
}

type ScanResult struct {
	Keys   []string
	Cursor uint64
}
