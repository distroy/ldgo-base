/*
 * Copyright (C) distroy
 */

package ldlog

import (
	"log/slog"

	"github.com/distroy/ldgo-base/ldlog/internal/slogtype_i1"
)

type (
	Level   = slogtype_i1.Level
	Attr    = slog.Attr
	Value   = slog.Value
	Record  = slog.Record
	Handler = slog.Handler
)

const (
	LevelTrace Level = slogtype_i1.LevelTrace
	LevelDebug Level = slogtype_i1.LevelDebug
	LevelInfo  Level = slogtype_i1.LevelInfo
	LevelWarn  Level = slogtype_i1.LevelWarn
	LevelError Level = slogtype_i1.LevelError
	LevelPanic Level = slogtype_i1.LevelPanic
)
