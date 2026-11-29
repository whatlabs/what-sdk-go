// Copyright (c) 2026 WhatLabs

// Command example demonstrates the key features of the mask package.
//
// Run with:
//
//	go run ./mask/docs/example
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/whatlabs/what-sdk-go/jsonx"
	"github.com/whatlabs/what-sdk-go/mask"
)

// Sample domain model used across the examples.
type Customer struct {
	FullName    string    `json:"full_name"   mask:"name"`
	Username    string    `json:"username"`
	Password    string    `json:"password,omitempty" mask:"omit"`
	DOB         string    `json:"dob"         mask:"dob"`
	Phone       string    `json:"phone"       mask:"phone"`
	Email       string    `json:"email"       mask:"email"`
	Address     string    `json:"address"     mask:"address"`
	Card        string    `json:"card"        mask:"card"`
	IBAN        string    `json:"iban"        mask:"iban"`
	SSN         string    `json:"ssn"         mask:"ssn"`
	NationalID  string    `json:"national_id" mask:"id"`
	ClientIP    string    `json:"client_ip"   mask:"ip"`
	DeviceMAC   string    `json:"device_mac"  mask:"mac"`
	APIKey      string    `json:"api_key"     mask:"token"`
	DatabaseDSN string    `json:"dsn"         mask:"url"`
	AccountCode string    `json:"account"     mask:"keep:2,4"`
	CreatedAt   time.Time `json:"created_at"`
}

type section struct {
	title string
	run   func() error
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("mask example failed: %v", err)
	}
}

func run() error {
	sections := []section{
		{"Built-In String Maskers & Hashing", demoStringMaskers},
		{"Type-Preserving Struct Clone (API Responses)", demoStructClone},
		{"Map-Based Sanitize & Key Rules (Headers / Audits)", demoSanitizeMap},
		{"Custom / Parameterized Rules & Reversible AES-GCM", demoCustomAndAES},
	}

	for i, s := range sections {
		fmt.Printf("\n[%d/%d] %s\n", i+1, len(sections), s.title)
		if err := s.run(); err != nil {
			return fmt.Errorf("%s: %w", s.title, err)
		}
	}
	return nil
}

func sampleCustomer() Customer {
	return Customer{
		FullName:    "Nguyễn Văn An",
		Username:    "an.nguyen",
		Password:    "super-secret" + "-password",
		DOB:         "1995-08-24",
		Phone:       "+84901234567",
		Email:       "an.nguyen@example.com",
		Address:     "123 Lê Lợi, P. Bến Nghé, Q. 1, TP. Hồ Chí Minh",
		Card:        "4111-1111-1111-1234",
		IBAN:        "DE89 3704 0044 0532 0130 00",
		SSN:         "123-45-6789",
		NationalID:  "079201012345",
		ClientIP:    "192.168.1.42",
		DeviceMAC:   "00:1A:2B:3C:4D:5E",
		APIKey:      "Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig1234",
		DatabaseDSN: "postgres://admin:secret@db.internal:5432/app?sslmode=require",
		AccountCode: "VN1234567890",
		CreatedAt:   time.Date(2026, 5, 10, 8, 30, 0, 0, time.UTC),
	}
}

func demoStringMaskers() error {
	fmt.Printf("  Phone   : %s\n", mask.Phone("+84901234567"))
	fmt.Printf("  Email   : %s\n", mask.Email("an.nguyen@example.com"))
	fmt.Printf("  Address : %s\n", mask.Address("1600 Amphitheater Pkwy, Mountain View, CA 94105"))
	fmt.Printf("  DOB     : %s\n", mask.DOB("1995-08-24"))
	fmt.Printf("  Card    : %s\n", mask.Card("4111-1111-1111-1234"))
	fmt.Printf("  IBAN    : %s\n", mask.IBAN("DE89 3704 0044 0532 0130 00"))
	fmt.Printf("  SSN     : %s\n", mask.SSN("123-45-6789"))
	fmt.Printf("  ID      : %s\n", mask.ID("079201012345"))
	fmt.Printf("  Name    : %s\n", mask.Name("Nguyễn Văn An"))
	fmt.Printf("  IP      : %s\n", mask.IP("192.168.1.42"))
	fmt.Printf("  MAC     : %s\n", mask.MAC("00:1A:2B:3C:4D:5E"))
	fmt.Printf("  URL     : %s\n", mask.URL("postgres://admin:secret@db.internal:5432/app?sslmode=require"))
	fmt.Printf("  Token   : %s\n", mask.Token("Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig1234"))
	fmt.Printf("  Keep    : %s\n", mask.Keep("VN1234567890", 2, 4))
	fmt.Printf("  Hash    : %s\n", mask.Hash("an.nguyen@example.com"))
	fmt.Printf("  HMAC    : %s\n", mask.HMAC("+84901234567", "org-pepper"))
	return nil
}

func demoStructClone() error {
	orig := sampleCustomer()
	safe := mask.Struct(orig)

	b, err := jsonx.Marshal(safe)
	if err != nil {
		return fmt.Errorf("marshal sanitized struct: %w", err)
	}
	fmt.Printf("  Safe API JSON  : %s\n", string(b))
	fmt.Printf("  Original intact: phone=%s\n", orig.Phone)
	return nil
}

func demoSanitizeMap() error {
	sanitized := mask.Sanitize(sampleCustomer())
	b, err := jsonx.Marshal(sanitized)
	if err != nil {
		return fmt.Errorf("marshal sanitized map: %w", err)
	}
	fmt.Printf("  Audit JSON  : %s\n", string(b))

	hdrMasker, err := mask.New(mask.WithKeyRules(map[string]string{
		"password":      mask.RuleOmit,
		"authorization": mask.RuleToken,
		"x-user-phone":  mask.RulePhone,
	}))
	if err != nil {
		return fmt.Errorf("create header masker: %w", err)
	}
	headers := map[string]string{
		"Authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig1234",
		"X-User-Phone":  "+84901234567",
		"Password":      "never-log",
		"X-Request-Id":  "req-101",
	}
	hb, err := jsonx.Marshal(mask.StructWith(hdrMasker, headers))
	if err != nil {
		return fmt.Errorf("marshal headers: %w", err)
	}
	fmt.Printf("  Headers JSON: %s\n", string(hb))
	return nil
}

func demoCustomAndAES() error {
	const key = "0123456789abcdef" // AES-128

	// Register a parameterized rule globally (works in both `mask` and `logger`).
	if err := mask.RegisterParamRule("pii", func(val, level string) string {
		if level == "strict" {
			return "[PII]"
		}
		return "PII:" + mask.Last4(val)
	}); err != nil {
		return fmt.Errorf("register global param rule: %w", err)
	}
	defer mask.UnregisterRule("pii")

	m, err := mask.New(
		mask.WithKey(key),
		mask.WithHashSalt("org-pepper"),
		mask.WithCustomRule("bank_ref", func(v string) string {
			return "REF-" + strings.ToUpper(mask.Last4(v))
		}),
	)
	if err != nil {
		return fmt.Errorf("create custom masker: %w", err)
	}

	type Payment struct {
		SessionToken string `json:"session_token" mask:"full"`
		BankRef      string `json:"bank_ref"      mask:"bank_ref"`
		CustomerCode string `json:"customer_code" mask:"pii:last4"`
		UserHash     string `json:"user_hash"     mask:"hash"`
	}

	safe := mask.StructWith(m, Payment{
		SessionToken: "sess-998877",
		BankRef:      "vcb20269911",
		CustomerCode: "CUST009911",
		UserHash:     "+84901234567",
	})
	decrypted, err := mask.Decrypt(safe.SessionToken, key)
	if err != nil {
		return fmt.Errorf("decrypt session token: %w", err)
	}
	fmt.Printf("  BankRef masked : %s\n", safe.BankRef)
	fmt.Printf("  PII param mask : %s\n", safe.CustomerCode)
	fmt.Printf("  Salted HMAC    : %s\n", safe.UserHash)
	fmt.Printf("  Token encrypted: %s\n", safe.SessionToken)
	fmt.Printf("  Token decrypted: %s\n", decrypted)
	return nil
}
