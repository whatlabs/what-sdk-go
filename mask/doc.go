// Copyright (c) 2026 WhatLabs

// Package mask provides zero-dependency PII masking, deterministic hashing,
// reversible AES-GCM redaction, and recursive struct/map sanitization for Go.
//
// It can be used independently across API responses, audit trails, webhooks,
// HTTP headers, notifications, observability pipelines, and structured logging
// without pulling in third-party dependencies.
//
// # Built-In Maskers
//
// Direct string functions cover common PII and secret formats following
// international compliance standards:
//   - [Phone]: ITU-T E.164 & local numbers (country/operator prefix + last 3 digits)
//   - [Email]: OWASP email redaction (first rune of local part + domain)
//   - [Card]: PCI-DSS v4.0 PAN masking (first 6 BIN + last 4 digits)
//   - [IBAN]: ISO 13616 / SEPA bank accounts (country + check digits + last 4)
//   - [SSN]: US SSA / IRS / NIST Social Security Numbers (last 4 digits only)
//   - [ID]: national IDs, CCCD, passports, and tax IDs (first 2 + last 3)
//   - [Address]: HIPAA Safe Harbor / GDPR postal addresses (coarse region + 3-digit ZIP)
//   - [DOB]: HIPAA Safe Harbor & ISO 8601 dates of birth (birth year only)
//   - [Name]: Unicode-safe per-word initial masking
//   - [IP]: GDPR IPv4 (/16), IPv6 (/32), and host:port anonymization
//   - [MAC]: IEEE 802 EUI-48/EUI-64 addresses (vendor OUI preserved, NIC masked)
//   - [URL]: RFC 3986 URL/DSN userinfo, query parameter values, and fragments
//   - [Token]: API keys, JWTs, and Authorization headers (first 4 + last 4)
//   - [First4], [Last4], and [Keep]: positional rune masking
//   - [Hash] and [HMAC]: deterministic pseudonymization for log correlation
//   - [Apply]: rule-name dispatch (fails closed to "***" on unknown rules)
//   - [Encrypt] and [Decrypt]: reversible AES-128/192/256-GCM base64 masking
//
// # Extensibility & Struct/Map Sanitization
//
// Tag struct fields with `mask:"<rule>"` (e.g., `mask:"omit"`, `mask:"full"`,
// `mask:"phone"`, `mask:"email"`, `mask:"card"`, `mask:"hash"`, `mask:"keep:2,4"`):
//
//   - [Struct] returns a sanitized clone preserving concrete Go type T
//     without mutating the input (ideal for API responses and DTOs).
//   - [Sanitize] converts structs with sensitive fields into map[string]any
//     with `omit` and `json:"-"` fields excluded (ideal for logs and audits).
//   - [RegisterRule] and [RegisterParamRule] register external custom rules
//     globally across `mask` and `logger` (e.g., `mask:"pii"`, `log:"mask:pii:strict"`).
//   - [Redactor] lets any custom type define its own sanitized output.
//   - [New] and [Masker.Clone] create configured [Masker] instances supporting
//     [WithKey], [WithHashSalt], [WithPlaceholder], [WithTagNames],
//     [WithCustomRule], [WithParamRule], [WithKeyRules], and [WithMaxDepth].
//
// # Quick Start
//
//	type User struct {
//		FullName string `json:"full_name" mask:"name"`
//		Password string `json:"password,omitempty" mask:"omit"`
//		Phone    string `json:"phone" mask:"phone"`
//		Email    string `json:"email" mask:"email"`
//	}
//
//	safe := mask.Struct(user)                  // typed User clone for API responses
//	audit := mask.Sanitize(user)               // map[string]any for logs & audits
//	maskedPhone := mask.Phone("+84901234567")  // "+84******567"
package mask
