// Copyright (c) 2026 WhatLabs

package jsonx

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"sync"
	"unsafe"
)

// Standard encoding/json type and error aliases for drop-in compatibility.
type (
	RawMessage            = json.RawMessage
	Number                = json.Number
	Delim                 = json.Delim
	Token                 = json.Token
	Marshaler             = json.Marshaler
	Unmarshaler           = json.Unmarshaler
	SyntaxError           = json.SyntaxError
	UnmarshalTypeError    = json.UnmarshalTypeError
	InvalidUnmarshalError = json.InvalidUnmarshalError
	MarshalerError        = json.MarshalerError
	UnsupportedTypeError  = json.UnsupportedTypeError
	UnsupportedValueError = json.UnsupportedValueError
)

// Encoder writes JSON values to an output stream (matches *encoding/json.Encoder).
type Encoder interface {
	Encode(v any) error
	SetIndent(prefix, indent string)
	SetEscapeHTML(on bool)
}

// Decoder reads and decodes JSON values from an input stream (matches *encoding/json.Decoder).
type Decoder interface {
	Decode(v any) error
	Buffered() io.Reader
	DisallowUnknownFields()
	UseNumber()
	InputOffset() int64
	More() bool
	Token() (Token, error)
}

// Engine returns the active JSON backend compiled for this platform ("sonic" or "goccy").
func Engine() string {
	return backendName
}

// Marshal returns the JSON encoding of v (fully compatible with encoding/json).
func Marshal(v any) ([]byte, error) {
	return marshal(v)
}

// MarshalString returns the JSON encoding of v as a string without an extra copy.
func MarshalString(v any) (string, error) {
	return marshalString(v)
}

// MarshalIndent is like Marshal but applies Indent to format the output.
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return marshalIndent(v, prefix, indent)
}

// AppendMarshal appends the JSON encoding of v directly to dst.
// On error, dst is returned with its original length preserved.
func AppendMarshal(dst []byte, v any) ([]byte, error) {
	return appendMarshal(dst, v)
}

// Unmarshal parses the JSON-encoded data into the value pointed to by v.
// The input slice may be safely mutated or reused after Unmarshal returns.
func Unmarshal(data []byte, v any) error {
	return unmarshal(data, v)
}

// UnmarshalString parses the JSON-encoded string into v without copying the input buffer.
func UnmarshalString(data string, v any) error {
	return unmarshalString(data, v)
}

// Valid reports whether data is a valid JSON encoding.
func Valid(data []byte) bool {
	return valid(data)
}

// ValidString reports whether data is a valid JSON encoding without allocating.
func ValidString(data string) bool {
	return valid(stringToBytes(data))
}

// Compact appends to dst the JSON-encoded src with insignificant whitespace removed.
func Compact(dst *bytes.Buffer, src []byte) error {
	return compact(dst, src)
}

// CompactString compacts a non-empty JSON string directly, or marshals any other value to compact JSON.
func CompactString(data any) (string, error) {
	if str, ok := data.(string); ok && str != "" {
		buf := bufPool.Get().(*bytes.Buffer)
		buf.Reset()
		buf.Grow(len(str))
		err := compact(buf, stringToBytes(str))
		var res string
		if err == nil {
			res = buf.String()
		}
		if buf.Cap() <= maxPooledBufCap {
			bufPool.Put(buf)
		}
		return res, err
	}
	return marshalString(data)
}

// Indent appends to dst an indented form of the JSON-encoded src.
func Indent(dst *bytes.Buffer, src []byte, prefix, indentStr string) error {
	return indent(dst, src, prefix, indentStr)
}

// HTMLEscape appends to dst the JSON-encoded src with HTML-unsafe characters escaped.
func HTMLEscape(dst *bytes.Buffer, src []byte) {
	htmlEscape(dst, src)
}

// NewEncoder returns a new streaming encoder that writes to w.
func NewEncoder(w io.Writer) Encoder {
	return newEncoder(w)
}

// NewDecoder returns a new streaming decoder that reads from r.
func NewDecoder(r io.Reader) Decoder {
	return newDecoder(r)
}

// Pretouch ahead-of-time compiles JIT metadata for type T on Sonic (no-op on goccy).
func Pretouch[T any]() error {
	return pretouch(reflect.TypeFor[T]())
}

// =============================================================================
// Internal Helpers
// =============================================================================

const maxPooledBufCap = 64 * 1024

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func stringToBytes(s string) []byte {
	// #nosec G103 -- zero-copy read-only view over immutable string for internal read-only consumers
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

func bytesToString(b []byte) string {
	// #nosec G103 -- zero-copy conversion of freshly allocated, unshared encoder output buffer
	return unsafe.String(unsafe.SliceData(b), len(b))
}

type fallbackSyntaxError struct {
	msg    string
	offset int64
}

func (e fallbackSyntaxError) Error() string { return e.msg }
func (e fallbackSyntaxError) As(target any) bool {
	if t, ok := target.(**json.SyntaxError); ok {
		*t = &json.SyntaxError{Offset: e.offset}
		return true
	}
	return false
}

func toStdSyntaxError(src []byte, offset int64, msg string) error {
	if len(src) > 0 && len(src) <= maxPooledBufCap {
		var discard any
		if err := json.Unmarshal(src, &discard); err != nil {
			return err
		}
	}
	return fallbackSyntaxError{msg: msg, offset: offset}
}
