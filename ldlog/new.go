/*
 * Copyright (C) distroy
 */

package ldlog

import (
	"io"
	"os"

	"github.com/distroy/ldgo-base/ldlog/internal/handler_i1"
)

func GetLogger(h Handler) *Logger { return newLogger(newCore(h)) }

type HandlerOptions = handler_i1.Options

func NewHandler(w io.Writer, opts *HandlerOptions) Handler {
	if w == nil {
		w = os.Stderr
	}
	if opts == nil {
		opts = &HandlerOptions{
			Caller: true,
			Level:  LevelInfo,
		}
	}
	return handler_i1.NewHandler(w, opts)
}

func New(h Handler, opts ...Option) *Logger {
	core := newCore(h)
	for _, opt := range opts {
		opt(&core)
	}
	return newLogger(core)
}
