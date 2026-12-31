/*
 * Copyright (C) distroy
 */

package slogtype_i1

import (
	"reflect"

	"github.com/distroy/ldgo-base/ldlog/internal/logref_i1"
)

func toType[T, S any](v S) T                 { return logref_i1.ToType[T](v) }
func asType[T any](v any, def ...T) T        { return logref_i1.AsType(v, def...) }
func checkTypeEqual(this, that reflect.Type) { logref_i1.CheckTypeEqual(this, that) }
