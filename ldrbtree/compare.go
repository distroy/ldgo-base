/*
 * Copyright (C) distroy
 */

package ldrbtree

import (
	"github.com/distroy/ldgo-base/internal/cmp_i0"
)

func DefaultCompare[T any](a, b T) int {
	return cmp_i0.Compare(a, b)
}
