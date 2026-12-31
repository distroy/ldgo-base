/*
 * Copyright (C) distroy
 */

package handler_i1

import (
	"log/slog"

	"github.com/distroy/ldgo-base/ldlog/internal/logref_i1"
	"github.com/distroy/ldgo-base/ldlog/internal/slogtype_i1"
)

func asType[T any](v any, def ...T) T { return logref_i1.AsType(v, def...) }

type (
	Level  = slogtype_i1.Level
	Kind   = slogtype_i1.Kind
	Attr   = slogtype_i1.Attr
	Value  = slogtype_i1.Value
	Source = slogtype_i1.Source
	Record = slogtype_i1.Record
)

// *** level begin ****

const (
	LevelTrace Level = slogtype_i1.LevelTrace
	LevelDebug Level = slogtype_i1.LevelDebug
	LevelInfo  Level = slogtype_i1.LevelInfo
	LevelWarn  Level = slogtype_i1.LevelWarn
	LevelError Level = slogtype_i1.LevelError
	LevelPanic Level = slogtype_i1.LevelPanic
)

// *** level end ****

// *** kind begin ****

const (
	KindAny       = slogtype_i1.KindAny
	KindBool      = slogtype_i1.KindBool
	KindDuration  = slogtype_i1.KindDuration
	KindFloat64   = slogtype_i1.KindFloat64
	KindInt64     = slogtype_i1.KindInt64
	KindString    = slogtype_i1.KindString
	KindTime      = slogtype_i1.KindTime
	KindUint64    = slogtype_i1.KindUint64
	KindGroup     = slogtype_i1.KindGroup
	KindLogValuer = slogtype_i1.KindLogValuer
)

// *** kind end ****

// *** source begin ****

func GetSourcePtr(v *slog.Source) *Source { return slogtype_i1.GetSourcePtr(v) }
func GetSource(v slog.Source) Source      { return slogtype_i1.GetSource(v) }

// *** source end ****

// *** value begin ****

func GetValuePtr(v *slog.Value) *Value { return slogtype_i1.GetValuePtr(v) }
func GetValue(v slog.Value) Value      { return slogtype_i1.GetValue(v) }

func CountEmptyGroups(as []Attr) int { return slogtype_i1.CountEmptyGroups(as) }

// *** value end ****

// *** attr begin ****

func GetAttrPtr(v *slog.Attr) *Attr { return slogtype_i1.GetAttrPtr(v) }
func GetAttr(v slog.Attr) Attr      { return slogtype_i1.GetAttr(v) }
func GetAttrs(v []slog.Attr) []Attr { return slogtype_i1.GetAttrs(v) }

func GetSAttrs(v []Attr) []slog.Attr { return slogtype_i1.GetSAttrs(v) }

// *** attr end ****

// *** record begin ****

func GetRecordPtr(v *slog.Record) *Record { return slogtype_i1.GetRecordPtr(v) }
func GetRecord(v slog.Record) Record      { return slogtype_i1.GetRecord(v) }

// *** record end ****
