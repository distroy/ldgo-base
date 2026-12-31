/*
 * Copyright (C) distroy
 */

package handler_i1

import (
	"github.com/distroy/ldgo-base/ldlog/internal/buf_i1"
)

type Buffer = buf_i1.Buffer

func newBuffer() *Buffer { return buf_i1.NewBuffer() }
