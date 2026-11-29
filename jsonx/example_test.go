// Copyright (c) 2026 WhatLabs

package jsonx_test

import (
	"fmt"
	"strings"

	"github.com/whatlabs/what-sdk-go/jsonx"
)

func ExampleMarshal() {
	type user struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	data, err := jsonx.Marshal(user{ID: 42, Name: "Alice"})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// {"id":42,"name":"Alice"}
}

func ExampleUnmarshal() {
	type user struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	var u user
	if err := jsonx.Unmarshal([]byte(`{"id":42,"name":"Alice"}`), &u); err != nil {
		panic(err)
	}
	fmt.Printf("%d:%s\n", u.ID, u.Name)
	// Output:
	// 42:Alice
}

func ExampleUnmarshalString() {
	type user struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	var u user
	if err := jsonx.UnmarshalString(`{"id":7,"name":"Bob"}`, &u); err != nil {
		panic(err)
	}
	fmt.Printf("%d:%s\n", u.ID, u.Name)
	// Output:
	// 7:Bob
}

func ExampleAppendMarshal() {
	buf := make([]byte, 0, 64)
	buf = append(buf, "payload="...)
	buf, err := jsonx.AppendMarshal(buf, map[string]int{"b": 2, "a": 1})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(buf))
	// Output:
	// payload={"a":1,"b":2}
}

func ExampleCompactString() {
	compact, err := jsonx.CompactString("{\n  \"id\": 1,\n  \"name\": \"John\"\n}")
	if err != nil {
		panic(err)
	}
	fmt.Println(compact)
	// Output:
	// {"id":1,"name":"John"}
}

func ExampleNewDecoder_token() {
	const input = `[{"id":9007199254740993},{"id":42}]`
	dec := jsonx.NewDecoder(strings.NewReader(input))
	dec.UseNumber()

	if _, err := dec.Token(); err != nil {
		panic(err)
	}
	for dec.More() {
		var row map[string]any
		if err := dec.Decode(&row); err != nil {
			panic(err)
		}
		fmt.Println(row["id"].(jsonx.Number))
	}
	if _, err := dec.Token(); err != nil {
		panic(err)
	}
	// Output:
	// 9007199254740993
	// 42
}
