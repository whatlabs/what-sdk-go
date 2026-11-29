// Copyright (c) 2026 WhatLabs

//go:build !amd64 && !arm64

package jsonx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"

	goccyjson "github.com/goccy/go-json"
)

const backendName = "goccy"

func marshal(v any) ([]byte, error) {
	b, err := goccyjson.Marshal(v)
	if err != nil {
		return nil, wrapGoccyErr(nil, err)
	}
	return b, nil
}

func marshalString(v any) (string, error) {
	b, err := marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func marshalIndent(v any, prefix, indentStr string) ([]byte, error) {
	b, err := goccyjson.MarshalIndent(v, prefix, indentStr)
	if err != nil {
		return nil, wrapGoccyErr(nil, err)
	}
	return b, nil
}

func appendMarshal(dst []byte, v any) ([]byte, error) {
	b, err := marshal(v)
	if err != nil {
		return dst, err
	}
	return append(dst, b...), nil
}

func unmarshal(data []byte, v any) error {
	if err := goccyjson.Unmarshal(data, v); err != nil {
		return wrapGoccyErr(data, err)
	}
	return nil
}

func unmarshalString(data string, v any) error {
	return unmarshal([]byte(data), v)
}

func valid(data []byte) bool {
	return goccyjson.Valid(data)
}

func validString(data string) bool {
	return goccyjson.Valid([]byte(data))
}

func newEncoder(w io.Writer) Encoder {
	return &goccyStreamEncoder{enc: goccyjson.NewEncoder(w)}
}

func newDecoder(r io.Reader) Decoder {
	return &goccyStreamDecoder{dec: goccyjson.NewDecoder(r)}
}

func compact(dst *bytes.Buffer, src []byte) error {
	if err := goccyjson.Compact(dst, src); err != nil {
		return wrapGoccyErr(src, err)
	}
	return nil
}

func indent(dst *bytes.Buffer, src []byte, prefix, indentStr string) error {
	if err := goccyjson.Indent(dst, src, prefix, indentStr); err != nil {
		return wrapGoccyErr(src, err)
	}
	return nil
}

func htmlEscape(dst *bytes.Buffer, src []byte) {
	goccyjson.HTMLEscape(dst, src)
}

func pretouch(_ reflect.Type) error {
	return nil
}

type goccyStreamEncoder struct {
	enc *goccyjson.Encoder
}

func (e *goccyStreamEncoder) Encode(v any) error {
	if err := e.enc.Encode(v); err != nil {
		return wrapGoccyErr(nil, err)
	}
	return nil
}

func (e *goccyStreamEncoder) SetIndent(prefix, indent string) { e.enc.SetIndent(prefix, indent) }
func (e *goccyStreamEncoder) SetEscapeHTML(on bool)           { e.enc.SetEscapeHTML(on) }

type goccyStreamDecoder struct {
	dec *goccyjson.Decoder
}

func (d *goccyStreamDecoder) Decode(v any) error {
	if err := d.dec.Decode(v); err != nil {
		return wrapGoccyErr(nil, err)
	}
	return nil
}

func (d *goccyStreamDecoder) Buffered() io.Reader    { return d.dec.Buffered() }
func (d *goccyStreamDecoder) DisallowUnknownFields() { d.dec.DisallowUnknownFields() }
func (d *goccyStreamDecoder) UseNumber()             { d.dec.UseNumber() }
func (d *goccyStreamDecoder) InputOffset() int64     { return d.dec.InputOffset() }
func (d *goccyStreamDecoder) More() bool             { return d.dec.More() }
func (d *goccyStreamDecoder) Token() (Token, error) {
	tok, err := d.dec.Token()
	if err != nil {
		return nil, wrapGoccyErr(nil, err)
	}
	return tok, nil
}

func wrapGoccyErr(src []byte, err error) error {
	if e, ok := errors.AsType[*goccyjson.InvalidUnmarshalError](err); ok {
		return &json.InvalidUnmarshalError{Type: e.Type}
	}
	if e, ok := errors.AsType[*goccyjson.UnmarshalTypeError](err); ok {
		return &json.UnmarshalTypeError{
			Value:  e.Value,
			Type:   e.Type,
			Offset: e.Offset,
			Struct: e.Struct,
			Field:  e.Field,
		}
	}
	if e, ok := errors.AsType[*goccyjson.UnsupportedTypeError](err); ok {
		return &json.UnsupportedTypeError{Type: e.Type}
	}
	if e, ok := errors.AsType[*goccyjson.UnsupportedValueError](err); ok {
		return &json.UnsupportedValueError{Value: e.Value, Str: e.Str}
	}
	if e, ok := errors.AsType[*goccyjson.MarshalerError](err); ok {
		return &json.MarshalerError{Type: e.Type, Err: e.Err}
	}
	if e, ok := errors.AsType[*goccyjson.SyntaxError](err); ok {
		return toStdSyntaxError(src, e.Offset, e.Error())
	}
	return err
}
