// Copyright (c) 2026 WhatLabs

package jsonx_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/whatlabs/what-sdk-go/jsonx"
)

// =============================================================================
// Shared Fixtures
// =============================================================================

type testUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	Active    bool      `json:"active"`
}

type spacedMarshaler struct{}

func (spacedMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`{ "x": 1,  "y": [ 2, 3 ] }`), nil
}

var errBoom = errors.New("marshal boom")

type failingMarshaler struct{}

func (failingMarshaler) MarshalJSON() ([]byte, error) { return nil, errBoom }

type customTag string

func (c customTag) MarshalJSON() ([]byte, error) { return jsonx.Marshal("tag:" + string(c)) }
func (c *customTag) UnmarshalJSON(data []byte) error {
	var s string
	if err := jsonx.Unmarshal(data, &s); err != nil {
		return err
	}
	*c = customTag(strings.TrimPrefix(s, "tag:"))
	return nil
}

// =============================================================================
// Core: Marshal, MarshalString, AppendMarshal, MarshalIndent, Unmarshal, Valid
// =============================================================================

func TestEngineAndPretouch(t *testing.T) {
	t.Parallel()

	if eng := jsonx.Engine(); eng != "sonic" && eng != "goccy" {
		t.Fatalf("Engine() = %q, want \"sonic\" or \"goccy\"", eng)
	}
	if err := jsonx.Pretouch[testUser](); err != nil {
		t.Fatalf("Pretouch[testUser]() error = %v", err)
	}
}

func TestMarshalAndStdlibParity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input any
	}{
		{"struct", testUser{ID: 1, Name: "Alice", Email: "a@b.com", CreatedAt: time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC), Active: true}},
		{"sorted map and HTML", map[string]string{"c": "3", "a": "1", "b": "<script>a & b</script>"}},
		{"compacted custom Marshaler", spacedMarshaler{}},
		{"custom Marshaler/Unmarshaler", customTag("v1")},
		{"nil, empty slice & map, pointer", struct {
			Nil   any            `json:"nil"`
			Slice []int          `json:"slice"`
			Map   map[string]int `json:"map"`
			Ptr   *string        `json:"ptr"`
			Num   jsonx.Number   `json:"num"`
			Raw   jsonx.RawMessage
		}{Slice: []int{}, Map: map[string]int{}, Ptr: new("hi"), Num: "9007199254740993", Raw: jsonx.RawMessage(`{"k":1}`)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want, err := json.Marshal(tt.input)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if got, err := jsonx.Marshal(tt.input); err != nil || !bytes.Equal(got, want) {
				t.Errorf("Marshal() = (%s, %v), want %s", got, err, want)
			}
			if got, err := jsonx.MarshalString(tt.input); err != nil || got != string(want) {
				t.Errorf("MarshalString() = (%s, %v), want %s", got, err, want)
			}
			if got, err := jsonx.AppendMarshal([]byte("p:"), tt.input); err != nil || string(got) != "p:"+string(want) {
				t.Errorf("AppendMarshal() = (%s, %v), want p:%s", got, err, want)
			}
			wantIndent, _ := json.MarshalIndent(tt.input, "", "  ")
			if got, err := jsonx.MarshalIndent(tt.input, "", "  "); err != nil || !bytes.Equal(got, wantIndent) {
				t.Errorf("MarshalIndent() = (%s, %v), want %s", got, err, wantIndent)
			}
		})
	}
}

func TestAppendMarshal_ErrorRollback(t *testing.T) {
	t.Parallel()

	got, err := jsonx.AppendMarshal([]byte("keep:"), struct {
		OK  string
		Bad chan int
	}{OK: "partial", Bad: make(chan int)})
	if err == nil {
		t.Fatal("AppendMarshal() error = nil, want non-nil")
	}
	if string(got) != "keep:" {
		t.Errorf("AppendMarshal() on error = %q, want \"keep:\"", got)
	}
}

func TestUnmarshalAndMutationSafety(t *testing.T) {
	t.Parallel()

	t.Run("bytes isolated from caller mutation", func(t *testing.T) {
		t.Parallel()

		buf := []byte(`{"id":7,"name":"Immutable","email":"safe@example.com","active":true}`)
		var u testUser
		if err := jsonx.Unmarshal(buf, &u); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		for i := range buf {
			buf[i] = 'X'
		}
		if u.ID != 7 || u.Name != "Immutable" || u.Email != "safe@example.com" || !u.Active {
			t.Fatalf("Unmarshal() corrupted after mutation: %+v", u)
		}
	})

	t.Run("UnmarshalString, Number, RawMessage, custom Unmarshaler", func(t *testing.T) {
		t.Parallel()

		type envelope struct {
			ID      jsonx.Number     `json:"id"`
			Tag     customTag        `json:"tag"`
			Payload jsonx.RawMessage `json:"payload"`
		}
		var env envelope
		raw := `{"id":9007199254740993,"tag":"tag:beta","payload":{"ok":true}}`
		if err := jsonx.UnmarshalString(raw, &env); err != nil {
			t.Fatalf("UnmarshalString() error = %v", err)
		}
		if id, err := env.ID.Int64(); err != nil || id != 9007199254740993 {
			t.Errorf("ID.Int64() = (%d, %v), want 9007199254740993", id, err)
		}
		if env.Tag != "beta" {
			t.Errorf("Tag = %q, want \"beta\"", env.Tag)
		}
		var inner map[string]bool
		if err := jsonx.Unmarshal(env.Payload, &inner); err != nil || !inner["ok"] {
			t.Errorf("Unmarshal(RawMessage) = (%v, %v), want map[ok:true]", inner, err)
		}
	})
}

func TestValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  bool
	}{
		{`{"id":1,"name":"John"}`, true},
		{`[1,2,3]`, true},
		{`"hello"`, true},
		{`123.45`, true},
		{`true`, true},
		{`null`, true},
		{`{"id":1,"name":}`, false},
		{`{"id":1,`, false},
		{``, false},
		{`   `, false},
	}

	for _, tt := range tests {
		if got := jsonx.Valid([]byte(tt.input)); got != tt.want {
			t.Errorf("Valid(%q) = %v, want %v", tt.input, got, tt.want)
		}
		if got := jsonx.ValidString(tt.input); got != tt.want {
			t.Errorf("ValidString(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// =============================================================================
// Error Compatibility with encoding/json
// =============================================================================

func TestStdlibErrorTypes(t *testing.T) {
	t.Parallel()

	t.Run("SyntaxError (small and oversized)", func(t *testing.T) {
		t.Parallel()

		var dst any
		for _, raw := range []string{`{"a":}`, `{"a":1} extra`, `{"a":"` + strings.Repeat("x", 65*1024) + `",}`} {
			err := jsonx.UnmarshalString(raw, &dst)
			if err == nil || err.Error() == "" {
				t.Fatalf("UnmarshalString(len=%d) error = %v, want non-empty error", len(raw), err)
			}
			if _, ok := errors.AsType[*jsonx.SyntaxError](err); !ok {
				t.Errorf("UnmarshalString(len=%d) error = %T, want *SyntaxError", len(raw), err)
			}
			if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
				t.Errorf("UnmarshalString(len=%d) error = %T, want *json.SyntaxError", len(raw), err)
			}
			if _, ok := errors.AsType[*jsonx.UnmarshalTypeError](err); ok {
				t.Errorf("UnmarshalString(len=%d) unexpectedly matched *UnmarshalTypeError", len(raw))
			}
		}
	})

	t.Run("UnmarshalTypeError", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			raw       string
			dst       func() any
			wantValue string
		}{
			{`  "str"`, func() any { return new(int) }, "string"},
			{`{"a":1}`, func() any { return new(int) }, "object"},
			{`[1]`, func() any { return new(int) }, "array"},
			{`true`, func() any { return new(int) }, "bool"},
			{`123`, func() any { return new(string) }, "number"},
		} {
			err := jsonx.UnmarshalString(tc.raw, tc.dst())
			typeErr, ok := errors.AsType[*jsonx.UnmarshalTypeError](err)
			if !ok {
				t.Errorf("UnmarshalString(%s) error = %T, want *UnmarshalTypeError", tc.raw, err)
				continue
			}
			if !strings.HasPrefix(typeErr.Value, tc.wantValue) {
				t.Errorf("UnmarshalString(%s) Value = %q, want prefix %q", tc.raw, typeErr.Value, tc.wantValue)
			}
		}
	})

	t.Run("InvalidUnmarshalError", func(t *testing.T) {
		t.Parallel()

		var nonPtr int
		for _, target := range []any{nil, nonPtr} {
			err := jsonx.Unmarshal([]byte(`123`), target)
			if _, ok := errors.AsType[*jsonx.InvalidUnmarshalError](err); !ok {
				t.Errorf("Unmarshal(target=%T) error = %T, want *InvalidUnmarshalError", target, err)
			}
		}
	})

	t.Run("UnsupportedTypeError, UnsupportedValueError, MarshalerError", func(t *testing.T) {
		t.Parallel()

		if _, err := jsonx.Marshal(make(chan int)); err == nil {
			t.Fatal("Marshal(chan) expected error")
		} else if _, ok := errors.AsType[*jsonx.UnsupportedTypeError](err); !ok {
			t.Errorf("Marshal(chan) error = %T, want *UnsupportedTypeError", err)
		}

		if _, err := jsonx.MarshalString(make(chan int)); err == nil {
			t.Fatal("MarshalString(chan) expected error")
		}
		if _, err := jsonx.MarshalIndent(make(chan int), "", "  "); err == nil {
			t.Fatal("MarshalIndent(chan) expected error")
		}

		if _, err := jsonx.Marshal(math.NaN()); err == nil {
			t.Fatal("Marshal(NaN) expected error")
		} else if _, ok := errors.AsType[*jsonx.UnsupportedValueError](err); !ok {
			t.Errorf("Marshal(NaN) error = %T, want *UnsupportedValueError", err)
		}

		if _, err := jsonx.Marshal(failingMarshaler{}); err == nil {
			t.Fatal("Marshal(failingMarshaler) expected error")
		} else if _, ok := errors.AsType[*jsonx.MarshalerError](err); !ok || !errors.Is(err, errBoom) {
			t.Errorf("Marshal(failingMarshaler) error = %T (%v), want *MarshalerError wrapping errBoom", err, err)
		}
	})
}

// =============================================================================
// Streaming: Encoder & Decoder (full encoding/json parity)
// =============================================================================

func TestEncoder(t *testing.T) {
	t.Parallel()

	var _ jsonx.Encoder = (*json.Encoder)(nil)

	input := map[string]string{"z": "<b>", "a": "1&2"}
	var wantBuf, gotBuf bytes.Buffer
	if err := json.NewEncoder(&wantBuf).Encode(input); err != nil {
		t.Fatalf("json.Encoder.Encode() error = %v", err)
	}
	if err := jsonx.NewEncoder(&gotBuf).Encode(input); err != nil {
		t.Fatalf("jsonx.Encoder.Encode() error = %v", err)
	}
	if gotBuf.String() != wantBuf.String() {
		t.Errorf("Encoder default = %q, want %q", gotBuf.String(), wantBuf.String())
	}

	var custom bytes.Buffer
	enc := jsonx.NewEncoder(&custom)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]string{"k": "a&b"}); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if want := "{\n  \"k\": \"a&b\"\n}\n"; custom.String() != want {
		t.Errorf("Encode(indent, noEscape) = %q, want %q", custom.String(), want)
	}
	if err := enc.Encode(make(chan int)); err == nil {
		t.Fatal("Encode(chan) expected error")
	} else if _, ok := errors.AsType[*jsonx.UnsupportedTypeError](err); !ok {
		t.Errorf("Encode(chan) error = %T, want *UnsupportedTypeError", err)
	}
}

func TestDecoder(t *testing.T) {
	t.Parallel()

	var _ jsonx.Decoder = (*json.Decoder)(nil)

	t.Run("stream Decode, More, InputOffset, Buffered", func(t *testing.T) {
		t.Parallel()

		dec := jsonx.NewDecoder(strings.NewReader(`{"a":1} {"b":2}`))
		if !dec.More() {
			t.Fatal("More() = false before first object")
		}
		var first map[string]int
		if err := dec.Decode(&first); err != nil || first["a"] != 1 {
			t.Fatalf("first Decode() = (%v, %v)", first, err)
		}
		if dec.InputOffset() <= 0 {
			t.Errorf("InputOffset() = %d, want > 0", dec.InputOffset())
		}
		rem, _ := io.ReadAll(dec.Buffered())
		if !strings.Contains(string(rem), `"b":2`) {
			t.Errorf("Buffered() = %q, want remaining object", rem)
		}
	})

	t.Run("DisallowUnknownFields and syntax error normalization", func(t *testing.T) {
		t.Parallel()

		type s struct {
			ID int `json:"id"`
		}
		dec := jsonx.NewDecoder(strings.NewReader(`{"id":1,"extra":true}`))
		dec.DisallowUnknownFields()
		var out s
		if err := dec.Decode(&out); err == nil {
			t.Error("Decode(unknown field) error = nil, want non-nil")
		}

		badDec := jsonx.NewDecoder(strings.NewReader(`{"bad":}`))
		var m map[string]any
		if err := badDec.Decode(&m); err == nil {
			t.Fatal("Decode(bad) expected error")
		} else if _, ok := errors.AsType[*jsonx.SyntaxError](err); !ok {
			t.Errorf("Decode(bad) error = %T, want *SyntaxError", err)
		}
	})

	t.Run("Token streaming with Delim, UseNumber, DisallowUnknownFields", func(t *testing.T) {
		t.Parallel()

		dec := jsonx.NewDecoder(strings.NewReader(`[{"id":9007199254740993},{"id":42}]`))
		dec.UseNumber()
		dec.DisallowUnknownFields()

		tok, err := dec.Token()
		if err != nil || tok != jsonx.Delim('[') {
			t.Fatalf("opening Token() = (%v, %v), want Delim('[')", tok, err)
		}

		var ids []int64
		for dec.More() {
			var row map[string]any
			if err := dec.Decode(&row); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			id, err := row["id"].(jsonx.Number).Int64()
			if err != nil {
				t.Fatalf("Number.Int64() error = %v", err)
			}
			ids = append(ids, id)
		}

		dec.UseNumber()
		dec.DisallowUnknownFields()
		if dec.InputOffset() <= 0 || dec.Buffered() == nil {
			t.Error("expected positive InputOffset() and non-nil Buffered() after Token()")
		}
		if tok, err := dec.Token(); err != nil || tok != jsonx.Delim(']') {
			t.Fatalf("closing Token() = (%v, %v), want Delim(']')", tok, err)
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			t.Fatalf("EOF Token() error = %v, want io.EOF", err)
		}
		if len(ids) != 2 || ids[0] != 9007199254740993 || ids[1] != 42 {
			t.Errorf("ids = %v, want [9007199254740993 42]", ids)
		}
	})
}

// =============================================================================
// Utilities: Compact, CompactString, Indent, HTMLEscape
// =============================================================================

func TestUtilities(t *testing.T) {
	t.Parallel()

	t.Run("Compact and Indent", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		if err := jsonx.Compact(&buf, []byte("{\n  \"a\": 1,\n  \"b\": 2\n}")); err != nil || buf.String() != `{"a":1,"b":2}` {
			t.Errorf("Compact() = (%q, %v)", buf.String(), err)
		}
		if err := jsonx.Compact(&buf, []byte(`{"a":}`)); err == nil {
			t.Error("Compact(invalid) error = nil, want non-nil")
		}

		buf.Reset()
		if err := jsonx.Indent(&buf, []byte(`{"a":1}`), "", "  "); err != nil || buf.String() != "{\n  \"a\": 1\n}" {
			t.Errorf("Indent() = (%q, %v)", buf.String(), err)
		}
		if err := jsonx.Indent(&buf, []byte(`{bad}`), "", "  "); err == nil {
			t.Error("Indent(invalid) error = nil, want non-nil")
		}
	})

	t.Run("CompactString", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			input   any
			want    string
			wantErr bool
		}{
			{"json string", "{\n  \"id\": 1,\n  \"name\": \"John\"\n}", `{"id":1,"name":"John"}`, false},
			{"struct", map[string]int{"b": 2, "a": 1}, `{"a":1,"b":2}`, false},
			{"empty string", "", `""`, false},
			{"nil", nil, "null", false},
			{"invalid string", `{ "id": }`, "", true},
			{"oversized json string", "{ " + strings.Repeat(`"a":1,`, 17000) + `"z": 2 }`, "", false},
			{"unmarshalable", make(chan int), "", true},
		}
		for _, tt := range tests {
			got, err := jsonx.CompactString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("CompactString(%s) error = %v, wantErr %v", tt.name, err, tt.wantErr)
				continue
			}
			if !tt.wantErr && tt.want != "" && got != tt.want {
				t.Errorf("CompactString(%s) = %q, want %q", tt.name, got, tt.want)
			}
		}
	})

	t.Run("HTMLEscape", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		jsonx.HTMLEscape(&buf, []byte(`{"html":"<script>a & b</script>"}`))
		if want := `{"html":"\u003cscript\u003ea \u0026 b\u003c/script\u003e"}`; buf.String() != want {
			t.Errorf("HTMLEscape() = %q, want %q", buf.String(), want)
		}
	})
}

// =============================================================================
// Concurrency Safety
// =============================================================================

func TestConcurrency(t *testing.T) {
	t.Parallel()

	var wg sync.WaitGroup
	for id := range 32 {
		wg.Go(func() {
			var scratch []byte
			for j := range 200 {
				switch j % 4 {
				case 0:
					if _, err := jsonx.Marshal(testUser{ID: int64(id), Name: "User"}); err != nil {
						t.Errorf("Marshal() error = %v", err)
					}
				case 1:
					var err error
					scratch, err = jsonx.AppendMarshal(scratch[:0], testUser{ID: int64(id), Name: "User"})
					if err != nil {
						t.Errorf("AppendMarshal() error = %v", err)
					}
				case 2:
					var u testUser
					if err := jsonx.Unmarshal([]byte(`{"id":1,"name":"Test"}`), &u); err != nil {
						t.Errorf("Unmarshal() error = %v", err)
					}
				case 3:
					var u testUser
					if err := jsonx.UnmarshalString(`{"id":1,"name":"Test"}`, &u); err != nil {
						t.Errorf("UnmarshalString() error = %v", err)
					}
				}
			}
		})
	}
	wg.Wait()
}
