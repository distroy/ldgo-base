/*
 * Copyright (C) distroy
 */

package ldcodec

import (
	"bytes"
	"encoding/json"
	"reflect"
)

type jsonCodecBase[T any] struct{}

func (c jsonCodecBase[T]) fillIfPointer(v *T) any {
	p := reflect.ValueOf(v).Elem()
	if p.Kind() != reflect.Ptr {
		return v
	}

	tmp := reflect.New(p.Type().Elem())
	p.Set(tmp)
	return p.Interface()
}

func Json[T any](_ ...T) Codec[T] {
	return JsonCodec[T]{}
}

type JsonCodec[T any] struct {
	jsonCodecBase[T]
}

func (c JsonCodec[T]) Marshal(v T) ([]byte, error) {
	buf := bytes.NewBuffer(nil)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		return nil, err
	}

	b := buf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	if bytes.Equal(b, []byte("null")) {
		return nil, nil
	}
	return b, nil
}

func (c JsonCodec[T]) Unmarshal(b []byte) (T, error) {
	var v T
	p := c.fillIfPointer(&v)
	return v, json.Unmarshal(b, p)
}
