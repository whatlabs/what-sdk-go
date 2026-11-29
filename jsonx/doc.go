// Copyright (c) 2026 WhatLabs

// Package jsonx provides a high-performance, architecture-aware JSON codec
// that is fully compatible with [encoding/json].
//
// # Backend Selection
//
// Backends are selected at compile time via Go build tags, incurring zero
// runtime dispatch overhead and linking only the active backend into the binary:
//
//   - amd64: ByteDance Sonic (JIT + AVX2/SSE4.2 SIMD)
//   - arm64: ByteDance Sonic (NEON SIMD)
//   - Other architectures: goccy/go-json (pure Go)
//
// Use [Engine] to inspect the compiled backend at runtime.
//
// # Compatibility
//
// Output semantics match [encoding/json] byte-for-byte: deterministic sorted
// map keys, HTML escaping (<, >, &, U+2028, U+2029), and compacted [Marshaler]
// output. Streaming [Encoder] and [Decoder] match [*encoding/json.Encoder] and
// [*encoding/json.Decoder] (including [Decoder.Token], [Decoder.More], and
// [Decoder.InputOffset]). Error values normalize to standard [encoding/json]
// error types ([SyntaxError], [UnmarshalTypeError], [InvalidUnmarshalError],
// [MarshalerError], [UnsupportedTypeError], [UnsupportedValueError]).
//
// # Performance Hot Paths
//
// Beyond the standard [encoding/json] API, jsonx provides allocation-conscious
// helpers for latency-sensitive code:
//
//   - [MarshalString], [UnmarshalString], and [ValidString] avoid []byte/string copies
//   - [AppendMarshal] encodes directly into caller-owned or pooled []byte buffers
//   - [Pretouch] ahead-of-time warms up Sonic JIT compilation at startup
//
// # Quick Start
//
//	type User struct {
//		ID   int64  `json:"id"`
//		Name string `json:"name"`
//	}
//
//	data, err := jsonx.Marshal(User{ID: 42, Name: "Alice"})
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	var user User
//	if err := jsonx.Unmarshal(data, &user); err != nil {
//		log.Fatal(err)
//	}
package jsonx
