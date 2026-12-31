/*
 * Copyright (C) distroy
 */

package ldlog

import "github.com/distroy/ldgo-base/ldlog/internal/handler_i1"

func GetLevelKey() string  { return handler_i1.LevelKey }
func GetCallerKey() string { return handler_i1.CallerKey }

func SetSequenceKey(key string) { handler_i1.SequenceKey = key }
func GetSequenceKey() string    { return handler_i1.SequenceKey }

type Option func(l *core)

func optAttr(key string, val any) Attr { return Reflect(key, val) }

func SetLevel(lvl Level) Option { return func(l *core) { l.withAttrs(optAttr(GetLevelKey(), lvl)) } }
func AddLevelTo(lvl Level) Option {
	return func(l *core) {
		if lvl <= l.Level() {
			return
		}
		l.withAttrs(optAttr(GetLevelKey(), lvl))
	}
}

func SetEnabler(e Enabler) Option { return func(l *core) { l.enabler = e } }
func SetSequence(s string) Option { return func(l *core) { l.withAttrs(optAttr(GetSequenceKey(), s)) } }

func EnableCaller(e bool) Option     { return func(l *core) { l.withAttrs(optAttr(GetCallerKey(), e)) } }
func AddCallerSkip(delta int) Option { return func(l *core) { l.callerSkip += delta } }
