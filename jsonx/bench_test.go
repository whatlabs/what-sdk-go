// Copyright (c) 2026 WhatLabs

package jsonx_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/whatlabs/what-sdk-go/jsonx"
)

var (
	benchBytesSink []byte
	benchBoolSink  bool
)

type benchConfig struct {
	DatabaseURL string            `json:"database_url"`
	Port        int               `json:"port"`
	Debug       bool              `json:"debug"`
	Features    []string          `json:"features"`
	Headers     map[string]string `json:"headers"`
}

type benchPayload struct {
	Users    []testUser             `json:"users"`
	Configs  []benchConfig          `json:"configs"`
	Metadata map[string]any         `json:"metadata"`
	Tags     []string               `json:"tags"`
	Settings map[string]benchConfig `json:"settings"`
}

func newBenchUser() testUser {
	return testUser{
		ID:        12345,
		Name:      "John Doe",
		Email:     "john.doe@example.com",
		CreatedAt: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		Active:    true,
	}
}

func newBenchLargePayload() benchPayload {
	cfg := benchConfig{
		DatabaseURL: "postgres://localhost:5432/mydb",
		Port:        8080,
		Debug:       true,
		Features:    []string{"feature1", "feature2", "feature3"},
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer token123",
			"X-Request-ID":  "req-123-456",
		},
	}
	users := make([]testUser, 10)
	for i := range users {
		users[i] = newBenchUser()
		users[i].ID = int64(i + 1)
	}
	configs := make([]benchConfig, 5)
	for i := range configs {
		configs[i] = cfg
		configs[i].Port = 8080 + i
	}
	return benchPayload{
		Users:    users,
		Configs:  configs,
		Metadata: map[string]any{"version": "1.0.0", "env": "production", "region": "us-east-1", "count": 100},
		Tags:     []string{"tag1", "tag2", "tag3", "tag4", "tag5"},
		Settings: map[string]benchConfig{"primary": cfg, "secondary": cfg},
	}
}

// BenchmarkCompare compares jsonx directly against native encoding/json.
func BenchmarkCompare(b *testing.B) {
	user := newBenchUser()
	userBytes, _ := json.Marshal(user)
	userStr := string(userBytes)
	large := newBenchLargePayload()
	largeBytes, _ := json.Marshal(large)
	largeStr := string(largeBytes)
	htmlSrc := []byte(`{"html":"<script>alert('xss') & done</script>","user":"john@example.com"}`)

	b.Run("MarshalSimple/Stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBytesSink, _ = json.Marshal(user)
		}
	})
	b.Run("MarshalSimple/JSONX", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBytesSink, _ = jsonx.Marshal(user)
		}
	})
	b.Run("MarshalSimple/AppendMarshal", func(b *testing.B) {
		buf := make([]byte, 0, 256)
		b.ReportAllocs()
		for b.Loop() {
			buf, _ = jsonx.AppendMarshal(buf[:0], user)
		}
		benchBytesSink = buf
	})

	b.Run("MarshalLarge/Stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBytesSink, _ = json.Marshal(large)
		}
	})
	b.Run("MarshalLarge/JSONX", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBytesSink, _ = jsonx.Marshal(large)
		}
	})

	b.Run("UnmarshalSimple/Stdlib", func(b *testing.B) {
		var dst testUser
		b.ReportAllocs()
		for b.Loop() {
			_ = json.Unmarshal(userBytes, &dst)
		}
	})
	b.Run("UnmarshalSimple/JSONX", func(b *testing.B) {
		var dst testUser
		b.ReportAllocs()
		for b.Loop() {
			_ = jsonx.Unmarshal(userBytes, &dst)
		}
	})
	b.Run("UnmarshalSimple/JSONXString", func(b *testing.B) {
		var dst testUser
		b.ReportAllocs()
		for b.Loop() {
			_ = jsonx.UnmarshalString(userStr, &dst)
		}
	})

	b.Run("UnmarshalLarge/Stdlib", func(b *testing.B) {
		var dst benchPayload
		b.ReportAllocs()
		for b.Loop() {
			_ = json.Unmarshal(largeBytes, &dst)
		}
	})
	b.Run("UnmarshalLarge/JSONX", func(b *testing.B) {
		var dst benchPayload
		b.ReportAllocs()
		for b.Loop() {
			_ = jsonx.Unmarshal(largeBytes, &dst)
		}
	})
	b.Run("UnmarshalLarge/JSONXString", func(b *testing.B) {
		var dst benchPayload
		b.ReportAllocs()
		for b.Loop() {
			_ = jsonx.UnmarshalString(largeStr, &dst)
		}
	})

	b.Run("ValidLarge/Stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBoolSink = json.Valid(largeBytes)
		}
	})
	b.Run("ValidLarge/JSONX", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchBoolSink = jsonx.Valid(largeBytes)
		}
	})

	b.Run("HTMLEscape/Stdlib", func(b *testing.B) {
		var buf bytes.Buffer
		b.ReportAllocs()
		for b.Loop() {
			buf.Reset()
			json.HTMLEscape(&buf, htmlSrc)
		}
	})
	b.Run("HTMLEscape/JSONX", func(b *testing.B) {
		var buf bytes.Buffer
		b.ReportAllocs()
		for b.Loop() {
			buf.Reset()
			jsonx.HTMLEscape(&buf, htmlSrc)
		}
	})
}

// BenchmarkParallel measures multi-goroutine throughput.
func BenchmarkParallel(b *testing.B) {
	user := newBenchUser()
	userBytes, _ := json.Marshal(user)
	userStr := string(userBytes)

	b.Run("Marshal", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_, _ = jsonx.Marshal(user)
			}
		})
	})

	b.Run("Unmarshal", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			var dst testUser
			for pb.Next() {
				_ = jsonx.Unmarshal(userBytes, &dst)
			}
		})
	})

	b.Run("UnmarshalString", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			var dst testUser
			for pb.Next() {
				_ = jsonx.UnmarshalString(userStr, &dst)
			}
		})
	})
}
