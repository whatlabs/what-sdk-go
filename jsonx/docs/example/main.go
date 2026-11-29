// Copyright (c) 2026 WhatLabs

// Command example demonstrates the key features of the jsonx package.
//
// Run with:
//
//	go run ./jsonx/docs/example
package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/whatlabs/what-sdk-go/jsonx"
)

// Sample domain models used across the examples.
type (
	User struct {
		ID        int64     `json:"id"`
		Name      string    `json:"name"`
		Email     string    `json:"email"`
		CreatedAt time.Time `json:"created_at"`
		Active    bool      `json:"active"`
	}

	Event struct {
		Type    string           `json:"type"`
		Payload jsonx.RawMessage `json:"payload"`
	}
)

type section struct {
	title string
	run   func() error
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("jsonx example failed: %v", err)
	}
}

func run() error {
	fmt.Printf("jsonx example (active engine: %s)\n", jsonx.Engine())

	// Warm up Sonic's JIT compiler once at startup (no-op on goccy).
	if err := jsonx.Pretouch[User](); err != nil {
		return fmt.Errorf("pretouch User: %w", err)
	}

	sections := []section{
		{"Basic Marshal & Unmarshal", demoBasic},
		{"Zero-Copy Strings & AppendMarshal", demoZeroCopy},
		{"Stream Encoder & Decoder (Token, Number)", demoStreaming},
		{"Delayed Decoding with RawMessage", demoRawMessage},
		{"Standard encoding/json Error Handling", demoErrorHandling},
		{"Formatting & Escaping Utilities", demoUtilities},
	}

	for i, s := range sections {
		fmt.Printf("\n[%d/%d] %s\n", i+1, len(sections), s.title)
		if err := s.run(); err != nil {
			return fmt.Errorf("%s: %w", s.title, err)
		}
	}
	return nil
}

func sampleUser() User {
	return User{
		ID:        42,
		Name:      "Alice",
		Email:     "alice@example.com",
		CreatedAt: time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		Active:    true,
	}
}

func demoBasic() error {
	user := sampleUser()

	data, err := jsonx.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	fmt.Printf("  Marshal (valid=%v): %s\n", jsonx.Valid(data), data)

	var decoded User
	if err := jsonx.Unmarshal(data, &decoded); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	fmt.Printf("  Unmarshal: %+v\n", decoded)

	pretty, err := jsonx.MarshalIndent(map[string]any{"b": 2, "a": 1}, "  ", "  ")
	if err != nil {
		return fmt.Errorf("marshal indent: %w", err)
	}
	fmt.Printf("  MarshalIndent:\n  %s\n", pretty)
	return nil
}

func demoZeroCopy() error {
	user := sampleUser()

	str, err := jsonx.MarshalString(user)
	if err != nil {
		return fmt.Errorf("marshal string: %w", err)
	}
	fmt.Printf("  MarshalString (valid=%v): %s\n", jsonx.ValidString(str), str)

	var decoded User
	if err := jsonx.UnmarshalString(str, &decoded); err != nil {
		return fmt.Errorf("unmarshal string: %w", err)
	}
	fmt.Printf("  UnmarshalString: %+v\n", decoded)

	// Append directly into a caller-owned buffer without intermediate allocations.
	buf := make([]byte, 0, 128)
	buf = append(buf, "event="...)
	buf, err = jsonx.AppendMarshal(buf, map[string]any{"user_id": user.ID, "action": "login"})
	if err != nil {
		return fmt.Errorf("append marshal: %w", err)
	}
	fmt.Printf("  AppendMarshal: %s\n", buf)
	return nil
}

func demoStreaming() error {
	var encoded bytes.Buffer
	enc := jsonx.NewEncoder(&encoded)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]string{"url": "https://example.com?a=1&b=2"}); err != nil {
		return fmt.Errorf("stream encode: %w", err)
	}
	fmt.Printf("  Encoder (no HTML escape): %s", encoded.String())

	// Token-based streaming with jsonx.Number preserves full 64-bit integer precision.
	dec := jsonx.NewDecoder(strings.NewReader(`[{"id":9007199254740993},{"id":42}]`))
	dec.UseNumber()

	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("opening token: %w", err)
	}
	for dec.More() {
		var row map[string]any
		if err := dec.Decode(&row); err != nil {
			return fmt.Errorf("stream decode: %w", err)
		}
		num, ok := row["id"].(jsonx.Number)
		if !ok {
			return fmt.Errorf("expected jsonx.Number, got %T", row["id"])
		}
		id, err := num.Int64()
		if err != nil {
			return fmt.Errorf("parse int64: %w", err)
		}
		fmt.Printf("  Decoder: exact int64=%d (offset=%d)\n", id, dec.InputOffset())
	}
	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("closing token: %w", err)
	}
	return nil
}

func demoRawMessage() error {
	const raw = `{"type":"user_created","payload":{"id":10,"name":"Bob","active":true}}`

	var event Event
	if err := jsonx.UnmarshalString(raw, &event); err != nil {
		return fmt.Errorf("unmarshal envelope: %w", err)
	}

	var user User
	if err := jsonx.Unmarshal(event.Payload, &user); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}
	fmt.Printf("  Envelope type=%q -> User=%+v\n", event.Type, user)
	return nil
}

func demoErrorHandling() error {
	var n int

	err := jsonx.UnmarshalString(`"not-a-number"`, &n)
	typeErr, ok := errors.AsType[*jsonx.UnmarshalTypeError](err)
	if !ok {
		return fmt.Errorf("expected *jsonx.UnmarshalTypeError, got %T: %w", err, err)
	}
	fmt.Printf("  UnmarshalTypeError: %v\n", typeErr)

	err = jsonx.UnmarshalString(`{"bad":}`, &n)
	syntaxErr, ok := errors.AsType[*jsonx.SyntaxError](err)
	if !ok {
		return fmt.Errorf("expected *jsonx.SyntaxError, got %T: %w", err, err)
	}
	fmt.Printf("  SyntaxError (offset=%d): %v\n", syntaxErr.Offset, syntaxErr)
	return nil
}

func demoUtilities() error {
	compact, err := jsonx.CompactString("{\n  \"id\": 1,\n  \"name\": \"Compact\"\n}")
	if err != nil {
		return fmt.Errorf("compact string: %w", err)
	}
	fmt.Printf("  CompactString: %s\n", compact)

	var indented bytes.Buffer
	if err := jsonx.Indent(&indented, []byte(compact), "  ", "  "); err != nil {
		return fmt.Errorf("indent: %w", err)
	}
	fmt.Printf("  Indent:\n  %s\n", indented.String())

	var escaped bytes.Buffer
	jsonx.HTMLEscape(&escaped, []byte(`{"html":"<b>safe & escaped</b>"}`))
	fmt.Printf("  HTMLEscape:    %s\n", escaped.String())
	return nil
}
