/*
 * Copyright (C) distroy
 */

package ldcodec

import (
	"reflect"
	"testing"
)

func TestJsonCodec(t *testing.T) {
	type object struct {
		Name  string  `json:"name"`
		Count int64   `json:"count"`
		Note  *string `json:"note"`
	}

	note := "<test>"
	value := object{
		Name:  "ldcodec",
		Count: 10,
		Note:  &note,
	}

	codec := Json[object]()
	data, err := codec.Marshal(value)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	wantData := `{"name":"ldcodec","count":10,"note":"<test>"}`
	if got := string(data); got != wantData {
		t.Fatalf("unexpected marshaled value, got %q, want %q", got, wantData)
	}

	got, err := codec.Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !reflect.DeepEqual(got, value) {
		t.Fatalf("unexpected unmarshaled value, got %#v, want %#v", got, value)
	}
}

func TestJsonCodec_Null(t *testing.T) {
	var value *struct {
		Name string `json:"name"`
	}

	data, err := Json[*struct {
		Name string `json:"name"`
	}]().Marshal(value)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("null should marshal to empty bytes, got %q", data)
	}

	got, err := Json[*struct {
		Name string `json:"name"`
	}]().Unmarshal([]byte(`{"name":"ldcodec"}`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got == nil || got.Name != "ldcodec" {
		t.Fatalf("unexpected decoded value: %#v", got)
	}
}
