// Copyright (c) 2026 WhatLabs

package mask_test

import (
	"testing"
	"time"

	"github.com/whatlabs/what-sdk-go/mask"
)

var (
	benchSinkStr string
	benchSinkAny any
)

type benchCustomer struct {
	FullName  string    `json:"full_name" mask:"name"`
	Username  string    `json:"username"`
	Password  string    `json:"password" mask:"omit"`
	Phone     string    `json:"phone" mask:"phone"`
	Email     string    `json:"email" mask:"email"`
	Card      string    `json:"card" mask:"card"`
	ClientIP  string    `json:"client_ip" mask:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type benchPlain struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	sampleCustomer = benchCustomer{
		FullName:  "Nguyễn Văn An",
		Username:  "alice",
		Password:  "super-secret-password",
		Phone:     "+84901234567",
		Email:     "alice@example.com",
		Card:      "4111-1111-1111-1234",
		ClientIP:  "192.168.1.42",
		CreatedAt: time.Date(2026, 5, 10, 8, 30, 0, 0, time.UTC),
	}
	samplePlain = benchPlain{
		ID:        42,
		Username:  "alice",
		CreatedAt: time.Date(2026, 5, 10, 8, 30, 0, 0, time.UTC),
	}
)

func BenchmarkMaskers(b *testing.B) {
	b.Run("Phone", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Phone("+84901234567")
		}
	})
	b.Run("Email", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Email("alice@example.com")
		}
	})
	b.Run("Card", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Card("4111-1111-1111-1234")
		}
	})
	b.Run("Token", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Token("Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig1234")
		}
	})
	b.Run("IP", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.IP("192.168.1.42")
		}
	})
	b.Run("URL", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.URL("postgres://admin:secret@db.internal:5432/app?sslmode=require")
		}
	})
	b.Run("Hash", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Hash("alice@example.com")
		}
	})
	b.Run("Address", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Address("1600 Amphitheater Pkwy, Mountain View, CA 94105")
		}
	})
	b.Run("IBAN", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.IBAN("DE89 3704 0044 0532 0130 00")
		}
	})
	b.Run("DOB", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.DOB("1995-08-24")
		}
	})
	b.Run("MAC", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.MAC("00:1A:2B:3C:4D:5E")
		}
	})
	b.Run("SSN", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.SSN("123-45-6789")
		}
	})
	b.Run("Name", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkStr = mask.Name("Nguyễn Văn An")
		}
	})
}

func BenchmarkStructOperations(b *testing.B) {
	b.Run("Sanitize/PlainStruct_FastPath", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkAny = mask.Sanitize(samplePlain)
		}
	})
	b.Run("Sanitize/SensitiveStruct", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkAny = mask.Sanitize(sampleCustomer)
		}
	})
	b.Run("Struct/SensitiveClone", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkAny = mask.Struct(sampleCustomer)
		}
	})
	keyMasker, _ := mask.New(mask.WithKeyRules(map[string]string{
		"password":      mask.RuleOmit,
		"authorization": mask.RuleToken,
		"phone":         mask.RulePhone,
	}))
	sampleHeaders := map[string]string{
		"Password":      "secret",
		"Authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig1234",
		"Phone":         "+84901234567",
		"X-Trace-Id":    "tr-42",
	}
	b.Run("Sanitize/MapKeyRules", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchSinkAny = keyMasker.Sanitize(sampleHeaders)
		}
	})
}

func BenchmarkParallel(b *testing.B) {
	b.Run("Phone", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_ = mask.Phone("+84901234567")
			}
		})
	})
	b.Run("Struct", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_ = mask.Struct(sampleCustomer)
			}
		})
	})
}
