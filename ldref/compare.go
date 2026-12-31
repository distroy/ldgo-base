/*
 * Copyright (C) distroy
 */

package ldref

import (
	"reflect"

	"github.com/distroy/ldgo-base/internal/cmp_i0"
)

func Compare(a, b interface{}) int {
	return cmp_i0.Compare(a, b)
}

func CompareReflect(a, b reflect.Value) int {
	return cmp_i0.CompareReflect(a, b)
}
