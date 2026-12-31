/*
 * Copyright (C) distroy
 */

package ldlog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"time"

	"github.com/distroy/ldgo-base/ldlog/internal/buf_i1"
	"github.com/distroy/ldgo-base/ldlog/internal/slogtype_i1"
)

const (
	formatFlag = false
)

func newCore(h Handler) core {
	return core{
		handler: wrapHandler(h),
		enabler: defaultEnabler{},
	}
}

type core struct {
	handler    logHandler
	enabler    Enabler
	callerSkip int
}

func (l *core) Enabler() Enabler { return l.enabler }
func (l *core) Handler() Handler { return l.handler }

func (l *core) Sync() error  { return l.handler.Sync() }
func (l *core) Close() error { return l.handler.Close() }

func (l *core) Level() Level     { return Level(l.handler.Level()) }
func (l *core) Sequence() string { return l.handler.Sequence() }

func (l *core) withAttrs(attr ...Attr) { l.handler = wrapHandler(l.handler.WithAttrs(attr)) }

func (l *core) ctx(c context.Context) context.Context {
	if c == nil {
		c = context.Background()
	}
	return c
}

func (l *core) Enabled(c context.Context, lvl Level) bool { return l.enabled(l.ctx(c), lvl, 1) }
func (l *core) enabled(c context.Context, lvl Level, skip int) bool {
	if l == nil || l.handler == nil || !l.handler.Enabled(c, lvl.Level()) {
		return false
	}
	return l.enabler.Enable(lvl, skip+1)
}

func (l *core) getCaller(skip int) uintptr {
	var pcs [1]uintptr
	// skip [runtime.Callers, this function, this function's caller]
	runtime.Callers(skip+2+l.callerSkip, pcs[:])
	return pcs[0]
}

func (l *core) writeRecord(c context.Context, lvl Level, r *Record) {
	c = l.ctx(c)
	_ = l.Handler().Handle(c, *r)
	if lvl < LevelPanic {
		return
	}
	l.Sync()
	// panic(rec2err(r))
	panic(errors.New(l.buildRecordStr(r)))
}

func (l *core) buildRecordStr(r *Record) string {
	if r.NumAttrs() == 0 {
		return r.Message
	}
	buf := buf_i1.NewBuffer()
	defer buf.Free()

	buf.AppendString(strings.TrimSuffix(r.Message, "."))
	buf.AppendString(". ")

	r.Attrs(func(a slog.Attr) bool {
		buf.AppendString(a.Key)
		buf.AppendString(":")

		v := slogtype_i1.GetValuePtr(&a.Value).Resolve()
		v.WriteToBuffer(buf)

		buf.WriteString(", ")
		return true
	})

	buf.TrimNewline()
	return strings.TrimSuffix(buf.String(), ", ")
}

func (l *core) log(c context.Context, lvl Level, skip int, msg string, args ...any) {
	c = l.ctx(c)
	if !l.enabled(c, lvl, skip+1) {
		return
	}
	pc := l.getCaller(skip + 1)
	r := slog.NewRecord(time.Now(), lvl.Level(), msg, pc)
	r.Add(args...)
	l.writeRecord(c, lvl, &r)
}

func (l *core) logFmt(c context.Context, lvl Level, skip int, format string, args ...any) {
	c = l.ctx(c)
	if !l.enabled(c, lvl, skip+1) {
		return
	}
	pc := l.getCaller(skip + 1)
	msg := fmt.Sprintf(format, args...)
	r := slog.NewRecord(time.Now(), lvl.Level(), msg, pc)
	// r.Add(args...)
	l.writeRecord(c, lvl, &r)
}

func (l *core) logAttrs(c context.Context, lvl Level, skip int, msg string, attrs ...Attr) {
	c = l.ctx(c)
	if !l.enabled(c, lvl, skip+1) {
		return
	}
	pc := l.getCaller(skip + 1)
	r := slog.NewRecord(time.Now(), lvl.Level(), msg, pc)
	r.AddAttrs(attrs...)
	l.writeRecord(c, lvl, &r)
}

func (l *core) logln(c context.Context, lvl Level, skip int, args ...any) {
	c = l.ctx(c)
	if !l.enabled(c, lvl, skip+1) {
		return
	}
	pc := l.getCaller(skip + 1)
	msg := sprintln(args)
	r := slog.NewRecord(time.Now(), lvl.Level(), msg, pc)
	// r.Add(args...)
	l.writeRecord(c, lvl, &r)
}

func (l *core) LogFmt(lvl Level, skip int, fmt string, args ...any) {
	l.logFmt(context.Background(), lvl, skip+1, fmt, args...)
}
func (l *core) LogAttrs(lvl Level, skip int, msg string, args ...Attr) {
	l.logAttrs(context.Background(), lvl, skip+1, msg, args...)
}
func (l *core) Logln(lvl Level, skip int, args ...any) {
	l.logln(context.Background(), lvl, skip+1, args...)
}
