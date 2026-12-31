/*
 * Copyright (C) distroy
 */

package ldlog

import (
	"fmt"

	"github.com/distroy/ldgo-base/ldlog/internal/attr_i1"
)

func SetBriefStringLen(n int) { attr_i1.SetBriefStringLen(n) }
func SetBriefArrayLen(n int)  { attr_i1.SetBriefArrayLen(n) }
func SetBriefMapLen(n int)    { attr_i1.SetBriefMapLen(n) }

func BriefString(key string, val string) Attr         { return attr_i1.BriefString(key, val) }
func BriefByteString(key string, val []byte) Attr     { return attr_i1.BriefByteString(key, val) }
func BriefStringer(key string, val fmt.Stringer) Attr { return attr_i1.BriefStringer(key, val) }

func BriefStringp(key string, val *string) Attr      { return attr_i1.BriefStringp(key, val) }
func BriefStrings(key string, val []string) Attr     { return attr_i1.BriefStrings(key, val) }
func BriefByteStrings(key string, val [][]byte) Attr { return attr_i1.BriefByteStrings(key, val) }
func BriefStringers[T fmt.Stringer](key string, val []T) Attr {
	return attr_i1.BriefStringers(key, val)
}

func BriefReflect(key string, val any) Attr { return attr_i1.BriefReflect(key, val) }
