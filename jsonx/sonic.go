// Copyright (c) 2026 WhatLabs

//go:build amd64 || arm64

package jsonx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/decoder"
	"github.com/bytedance/sonic/encoder"
)

const (
	backendName         = "sonic"
	htmlEscapePadding   = 64
	sonicStdEncoderOpts = encoder.CompatibleWithStd
)

var (
	sonicStdAPI = sonic.Config{
		EscapeHTML:       true,
		SortMapKeys:      true,
		CompactMarshaler: true,
	}.Froze()

	sonicDecoderPool = sync.Pool{
		New: func() any { return decoder.NewDecoder("") },
	}
)

func marshal(v any) ([]byte, error) {
	b, err := encoder.Encode(v, sonicStdEncoderOpts)
	if err != nil {
		return nil, wrapSonicMarshalErr(v, err)
	}
	return b, nil
}

func marshalString(v any) (string, error) {
	s, err := sonicStdAPI.MarshalToString(v)
	if err != nil {
		return "", wrapSonicMarshalErr(v, err)
	}
	return s, nil
}

func marshalIndent(v any, prefix, indentStr string) ([]byte, error) {
	b, err := encoder.EncodeIndented(v, prefix, indentStr, sonicStdEncoderOpts)
	if err != nil {
		return nil, wrapSonicMarshalErr(v, err)
	}
	return b, nil
}

func appendMarshal(dst []byte, v any) ([]byte, error) {
	origLen := len(dst)
	if err := encoder.EncodeInto(&dst, v, sonicStdEncoderOpts); err != nil {
		return dst[:origLen], wrapSonicMarshalErr(v, err)
	}
	return dst, nil
}

func unmarshal(data []byte, v any) error {
	return unmarshalString(string(data), v)
}

func unmarshalString(data string, v any) error {
	dec := sonicDecoderPool.Get().(*decoder.Decoder)
	dec.Reset(data)
	err := dec.Decode(v)
	if err == nil {
		err = dec.CheckTrailings()
	}
	dec.Reset("")
	sonicDecoderPool.Put(dec)
	if err != nil {
		return wrapSonicUnmarshalErr(err)
	}
	return nil
}

func valid(data []byte) bool {
	ok, _ := encoder.Valid(data)
	return ok
}

func validString(data string) bool {
	return sonic.ValidString(data)
}

func newEncoder(w io.Writer) Encoder {
	enc := encoder.NewStreamEncoder(w)
	enc.Opts = sonicStdEncoderOpts
	return enc
}

func newDecoder(r io.Reader) Decoder {
	return &sonicStreamDecoder{r: r, dec: decoder.NewStreamDecoder(r)}
}

func compact(dst *bytes.Buffer, src []byte) error {
	return json.Compact(dst, src)
}

func indent(dst *bytes.Buffer, src []byte, prefix, indentStr string) error {
	return json.Indent(dst, src, prefix, indentStr)
}

func htmlEscape(dst *bytes.Buffer, src []byte) {
	dst.Grow(len(src) + htmlEscapePadding)
	_, _ = dst.Write(encoder.HTMLEscape(dst.AvailableBuffer(), src))
}

func pretouch(t reflect.Type) error {
	return sonic.Pretouch(t)
}

// sonicStreamDecoder runs on Sonic's SIMD StreamDecoder and lazily switches to
// encoding/json.Decoder only if Token() is called.
type sonicStreamDecoder struct {
	r                     io.Reader
	dec                   *decoder.StreamDecoder
	std                   *json.Decoder
	offsetBase            int64
	useNumber             bool
	disallowUnknownFields bool
}

func (d *sonicStreamDecoder) Decode(v any) error {
	if d.std != nil {
		return d.std.Decode(v)
	}
	if err := d.dec.Decode(v); err != nil {
		return wrapSonicUnmarshalErr(err)
	}
	return nil
}

func (d *sonicStreamDecoder) Buffered() io.Reader {
	if d.std != nil {
		return d.std.Buffered()
	}
	return d.dec.Buffered()
}

func (d *sonicStreamDecoder) DisallowUnknownFields() {
	d.disallowUnknownFields = true
	if d.std != nil {
		d.std.DisallowUnknownFields()
		return
	}
	d.dec.DisallowUnknownFields()
}

func (d *sonicStreamDecoder) UseNumber() {
	d.useNumber = true
	if d.std != nil {
		d.std.UseNumber()
		return
	}
	d.dec.UseNumber()
}

func (d *sonicStreamDecoder) InputOffset() int64 {
	if d.std != nil {
		return d.offsetBase + d.std.InputOffset()
	}
	return d.dec.InputOffset()
}

func (d *sonicStreamDecoder) More() bool {
	if d.std != nil {
		return d.std.More()
	}
	return d.dec.More()
}

func (d *sonicStreamDecoder) Token() (Token, error) {
	if d.std == nil {
		d.offsetBase = d.dec.InputOffset()
		d.std = json.NewDecoder(io.MultiReader(d.dec.Buffered(), d.r))
		if d.useNumber {
			d.std.UseNumber()
		}
		if d.disallowUnknownFields {
			d.std.DisallowUnknownFields()
		}
	}
	return d.std.Token()
}

var jsonValueKinds = [256]string{
	'"': "string",
	'{': "object",
	'[': "array",
	't': "bool",
	'f': "bool",
	'n': "null",
	'-': "number",
	'0': "number", '1': "number", '2': "number", '3': "number", '4': "number",
	'5': "number", '6': "number", '7': "number", '8': "number", '9': "number",
}

func wrapSonicMarshalErr(v any, err error) error {
	if _, ok := errors.AsType[*json.UnsupportedTypeError](err); ok {
		return err
	}
	if _, ok := errors.AsType[*json.UnsupportedValueError](err); ok {
		return err
	}
	return &json.MarshalerError{Type: reflect.TypeOf(v), Err: err}
}

func wrapSonicUnmarshalErr(err error) error {
	if mte, ok := errors.AsType[*decoder.MismatchTypeError](err); ok {
		return &json.UnmarshalTypeError{
			Value:  detectValueKind(mte.Src, mte.Pos),
			Type:   mte.Type,
			Offset: int64(mte.Pos),
		}
	}
	if se, ok := errors.AsType[decoder.SyntaxError](err); ok {
		return toStdSyntaxError([]byte(se.Src), int64(se.Pos), se.Error())
	}
	return err
}

func detectValueKind(src string, pos int) string {
	var kind string
	if pos >= 0 && pos < len(src) {
		if s := strings.TrimLeft(src[pos:], " \t\r\n"); s != "" {
			kind = jsonValueKinds[s[0]]
		}
	}
	return kind
}
