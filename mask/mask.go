// Copyright (c) 2026 WhatLabs

package mask

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

// Sentinel errors returned by functions and options in this package.
// Callers can match them programmatically with [errors.Is].
var (
	// ErrInvalidKey is returned when an AES key is empty or not 16, 24, or 32 bytes.
	ErrInvalidKey = errors.New("mask: invalid encryption key")

	// ErrInvalidCiphertext is returned when a masked value is invalid base64 or truncated.
	ErrInvalidCiphertext = errors.New("mask: invalid ciphertext")

	// ErrDecryptFailed is returned when AES-GCM authentication or decryption fails.
	ErrDecryptFailed = errors.New("mask: decryption failed")

	// ErrInvalidOption is returned when an [Option] argument is invalid.
	ErrInvalidOption = errors.New("mask: invalid option")

	// ErrInvalidRule is returned when a rule name or function registered via
	// [RegisterRule] or [RegisterParamRule] is invalid.
	ErrInvalidRule = errors.New("mask: invalid rule")
)

const (
	// DefaultTagName is the default struct tag key inspected by [Masker].
	DefaultTagName = "mask"

	// DefaultPlaceholder is the default replacement string for full redaction.
	DefaultPlaceholder = "***"

	// DefaultMaxDepth is the default maximum recursion depth when sanitizing nested values.
	DefaultMaxDepth = 32

	// RuleOmit excludes a field from [Sanitize] maps and zeroes it in [Struct].
	RuleOmit = "omit"

	// RuleFull replaces a field with the placeholder or AES-GCM ciphertext when a key is set.
	RuleFull = "full"

	// RulePhone masks middle digits of a phone number while keeping the leading
	// prefix and last 3 digits.
	RulePhone = "phone"

	// RuleEmail masks the local part of an email address while preserving the
	// first rune and domain.
	RuleEmail = "email"

	// RuleCard applies PCI-DSS compliant PAN masking (first 6 + last 4 digits).
	RuleCard = "card"

	// RuleToken masks API keys, JWTs, and Authorization headers (first 4 + last 4).
	RuleToken = "token"

	// RuleName masks each whitespace-separated word of a personal name (Unicode-safe).
	RuleName = "name"

	// RuleIP anonymizes IPv4, IPv6, and host:port addresses.
	RuleIP = "ip"

	// RuleURL masks userinfo credentials, query parameter values, and fragments in URLs/DSNs.
	RuleURL = "url"

	// RuleID masks identity numbers (CCCD, passport, tax ID) keeping first 2 + last 3.
	RuleID = "id"

	// RuleAddress masks street/apartment details while keeping the coarse region
	// (city/state/country) and HIPAA 3-digit ZIP truncation.
	RuleAddress = "address"

	// RuleSSN applies US SSA / IRS / NIST masking, retaining only the last 4 digits.
	RuleSSN = "ssn"

	// RuleIBAN applies ISO 13616 / SEPA masking, retaining the country code,
	// 2 check digits, and last 4 characters while preserving grouping spaces.
	RuleIBAN = "iban"

	// RuleDOB applies HIPAA Safe Harbor / ISO 8601 masking, retaining only the
	// 4-digit birth year.
	RuleDOB = "dob"

	// RuleMAC applies IEEE 802 masking, preserving the 24-bit vendor OUI and
	// masking device-identifying NIC octets.
	RuleMAC = "mac"

	// RuleFirst4 keeps the first 4 runes and masks the rest.
	RuleFirst4 = "first4"

	// RuleLast4 masks all characters except the last 4 runes.
	RuleLast4 = "last4"

	// RuleHash deterministically pseudonymizes a value via SHA-256 (or HMAC-SHA256
	// when [WithHashSalt] is configured on a [Masker]).
	RuleHash = "hash"
)

const (
	actionNone byte = iota
	actionOmit
	actionFull
	actionPhone
	actionEmail
	actionCard
	actionToken
	actionName
	actionIP
	actionURL
	actionID
	actionAddress
	actionSSN
	actionIBAN
	actionDOB
	actionMAC
	actionHash
	actionKeep
	actionCustom
	actionParam
)

// RuleFunc transforms a raw string value into its masked representation.
type RuleFunc func(value string) string

// ParamRuleFunc transforms a raw string value using a tag parameter
// (e.g., `mask:"pii:strict"` passes param="strict").
type ParamRuleFunc func(value, param string) string

// Redactor allows any custom type to define its own sanitized representation
// during [Sanitize] and [Struct] (similar to json.Marshaler).
type Redactor interface {
	Redact() any
}

type parsedRule struct {
	action     byte
	keepPrefix int
	keepSuffix int
	param      string
	customFn   RuleFunc
	paramFn    ParamRuleFunc
}

var (
	aeadCache sync.Map // map[[32]byte]cipher.AEAD

	globalRulesMu     sync.RWMutex
	globalRules       = make(map[string]RuleFunc)
	globalParamRules  = make(map[string]ParamRuleFunc)
	globalRulesActive atomic.Bool
	globalRulesVer    atomic.Uint64

	builtinRules = map[string]parsedRule{
		RuleOmit:    {action: actionOmit},
		RuleFull:    {action: actionFull},
		"mask":      {action: actionFull},
		"true":      {action: actionFull},
		RulePhone:   {action: actionPhone},
		RuleEmail:   {action: actionEmail},
		RuleCard:    {action: actionCard},
		RuleToken:   {action: actionToken},
		RuleName:    {action: actionName},
		RuleIP:      {action: actionIP},
		RuleURL:     {action: actionURL},
		RuleID:      {action: actionID},
		RuleAddress: {action: actionAddress},
		RuleSSN:     {action: actionSSN},
		RuleIBAN:    {action: actionIBAN},
		RuleDOB:     {action: actionDOB},
		RuleMAC:     {action: actionMAC},
		RuleHash:    {action: actionHash},
		RuleFirst4:  {action: actionKeep, keepPrefix: 4},
		RuleLast4:   {action: actionKeep, keepSuffix: 4},
	}

	simpleRuleFuncs = [...]RuleFunc{
		actionPhone:   Phone,
		actionEmail:   Email,
		actionCard:    Card,
		actionToken:   Token,
		actionName:    Name,
		actionIP:      IP,
		actionURL:     URL,
		actionID:      ID,
		actionAddress: Address,
		actionSSN:     SSN,
		actionIBAN:    IBAN,
		actionDOB:     DOB,
		actionMAC:     MAC,
	}
)

func isReservedRuleName(name string) bool {
	return name == RuleOmit || name == RuleFull || name == "mask" || name == "true"
}

// RegisterRule registers a custom masking rule globally under name. Registered
// rules automatically work with [Apply], [Sanitize], [Struct], every [Masker],
// and `logger` tags (e.g., `mask:"pii"` and `log:"mask:pii"`). Built-in
// formatting rules (such as [RulePhone]) may be overridden globally, while
// structural directives ("omit", "full", "mask", "true") are reserved and
// cannot be overridden.
func RegisterRule(name string, fn RuleFunc) error {
	name = strings.TrimSpace(name)
	if name == "" || isReservedRuleName(name) {
		return fmt.Errorf("%w: name %q is empty or reserved", ErrInvalidRule, name)
	}
	if fn == nil {
		return fmt.Errorf("%w: rule %q function must not be nil", ErrInvalidRule, name)
	}
	globalRulesMu.Lock()
	globalRules[name] = fn
	globalRulesActive.Store(true)
	globalRulesMu.Unlock()
	globalRulesVer.Add(1)
	return nil
}

// RegisterParamRule registers a parameterized custom masking rule globally
// under name (e.g., registering "pii" enables tags like `mask:"pii:strict"`
// and `log:"mask:pii:strict"` across `mask` and `logger`). Names must not be
// reserved or contain ':'.
func RegisterParamRule(name string, fn ParamRuleFunc) error {
	name = strings.TrimSpace(name)
	if name == "" || isReservedRuleName(name) || strings.ContainsRune(name, ':') {
		return fmt.Errorf("%w: param rule name %q is empty, reserved, or contains ':'", ErrInvalidRule, name)
	}
	if fn == nil {
		return fmt.Errorf("%w: param rule %q function must not be nil", ErrInvalidRule, name)
	}
	globalRulesMu.Lock()
	globalParamRules[name] = fn
	globalRulesActive.Store(true)
	globalRulesMu.Unlock()
	globalRulesVer.Add(1)
	return nil
}

// UnregisterRule removes a globally registered simple or parameterized rule
// and invalidates cached struct metadata across all [Masker] instances.
func UnregisterRule(name string) {
	name = strings.TrimSpace(name)
	globalRulesMu.Lock()
	delete(globalRules, name)
	delete(globalParamRules, name)
	globalRulesActive.Store(len(globalRules) > 0 || len(globalParamRules) > 0)
	globalRulesMu.Unlock()
	globalRulesVer.Add(1)
}

func lookupGlobalRule(name string) (RuleFunc, bool) {
	if !globalRulesActive.Load() {
		return nil, false
	}
	globalRulesMu.RLock()
	fn, ok := globalRules[name]
	globalRulesMu.RUnlock()
	return fn, ok
}

func lookupGlobalParamRule(name string) (ParamRuleFunc, bool) {
	if !globalRulesActive.Load() {
		return nil, false
	}
	globalRulesMu.RLock()
	fn, ok := globalParamRules[name]
	globalRulesMu.RUnlock()
	return fn, ok
}

// Apply masks value according to a rule name such as [RulePhone], [RuleEmail],
// [RuleAddress], [RuleDOB], [RuleCard], [RuleIBAN], [RuleSSN], [RuleID],
// [RuleName], [RuleIP], [RuleMAC], [RuleURL], [RuleToken], [RuleHash],
// [RuleFirst4], [RuleLast4], [RuleFull], [RuleOmit], "keep:<prefix>,<suffix>",
// or any globally registered custom rule. Optional "mask:" prefixes (e.g.,
// "mask:phone") are accepted. Passing [RuleOmit] returns an empty string;
// unrecognized rules fail closed and return [DefaultPlaceholder].
func Apply(value, rule string) string {
	return defaultMasker.Apply(value, rule)
}

// Phone masks the middle digits of a phone number while keeping the country
// code / operator prefix and trailing digits, preserving formatting separators
// (e.g., "+84901234567" -> "+84******567", "0901234567" -> "090****567",
// "91234567" -> "91****67").
func Phone(s string) string {
	trimmed := strings.TrimSpace(s)
	digits := countASCIIDigits(trimmed)
	switch {
	case digits <= 4:
		return DefaultPlaceholder
	case digits <= 6:
		return maskASCIIDigits(trimmed, digits, 0, 2)
	case digits <= 8:
		return maskASCIIDigits(trimmed, digits, 2, 2)
	case strings.HasPrefix(trimmed, "+"):
		return maskASCIIDigits(trimmed, digits, 2, 3)
	default:
		return maskASCIIDigits(trimmed, digits, 3, 3)
	}
}

// Email masks the local part of an email address per RFC 5321 / OWASP
// guidelines, trimming whitespace, splitting on the last '@' so quoted local
// parts cannot leak, and preserving the first rune and domain
// (e.g., "alice@example.com" -> "a***@example.com").
func Email(s string) string {
	trimmed := strings.TrimSpace(s)
	at := strings.LastIndexByte(trimmed, '@')
	if at <= 0 || at == len(trimmed)-1 {
		return DefaultPlaceholder
	}
	local, domain := trimmed[:at], trimmed[at+1:]
	_, size := utf8.DecodeRuneInString(local)
	need := size + len(DefaultPlaceholder) + 1 + len(domain)
	var stack [64]byte
	var buf []byte
	if need <= len(stack) {
		buf = stack[:0]
	} else {
		buf = make([]byte, 0, need)
	}
	buf = append(buf, local[:size]...)
	buf = append(buf, DefaultPlaceholder...)
	buf = append(buf, '@')
	buf = append(buf, domain...)
	return string(buf)
}

// Card applies PCI-DSS v4.0 compliant PAN masking, retaining at most the first
// 6 (BIN) and last 4 digits for standard 14–19 digit cards and only the last 4
// digits for shorter 5–13 digit numbers while preserving separators
// (e.g., "4111-1111-1111-1234" -> "4111-11**-****-1234").
func Card(s string) string {
	trimmed := strings.TrimSpace(s)
	digits := countASCIIDigits(trimmed)
	switch {
	case digits <= 4:
		return DefaultPlaceholder
	case digits < 14:
		return maskASCIIDigits(trimmed, digits, 0, 4)
	default:
		return maskASCIIDigits(trimmed, digits, 6, 4)
	}
}

// Token masks secrets, API keys, JWTs, and HTTP Authorization headers while
// keeping 4 leading and 4 trailing characters for secrets of at least 12 runes
// (shorter secrets fail closed to [DefaultPlaceholder])
// (e.g., "Bearer eyJhbGci.payload.1234" -> "Bearer eyJh***1234").
func Token(s string) string {
	trimmed := strings.TrimSpace(s)
	prefix := ""
	cred := trimmed
	if scheme, rest, ok := strings.Cut(trimmed, " "); ok && isAuthScheme(scheme) {
		prefix = scheme + " "
		cred = strings.TrimSpace(rest)
	}
	if utf8.RuneCountInString(cred) < 12 {
		return prefix + DefaultPlaceholder
	}
	headEnd := runeByteOffsetFromStart(cred, 4)
	tailStart := runeByteOffsetFromEnd(cred, 4)
	// Max length: 7 ("Bearer ") + 16 (4 UTF-8 runes) + 3 ("***") + 16 (4 UTF-8 runes) = 42 bytes.
	var stack [48]byte
	buf := stack[:0]
	buf = append(buf, prefix...)
	buf = append(buf, cred[:headEnd]...)
	buf = append(buf, DefaultPlaceholder...)
	buf = append(buf, cred[tailStart:]...)
	return string(buf)
}

// Name masks each whitespace-separated word of a personal name while keeping
// the first rune of each word (Unicode-safe, e.g., "Nguyễn Văn An" -> "N*** V*** A***").
func Name(s string) string {
	var stack [64]byte
	buf := stack[:0]
	inWord := false
	wroteAny := false

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) {
			inWord = false
			i += size
			continue
		}
		if !inWord {
			if wroteAny {
				buf = append(buf, ' ')
			}
			buf = append(buf, s[i:i+size]...)
			buf = append(buf, DefaultPlaceholder...)
			inWord = true
			wroteAny = true
		}
		i += size
	}
	if !wroteAny {
		return DefaultPlaceholder
	}
	return string(buf)
}

// IP anonymizes IPv4 (/16), IPv6 (/32), and host:port addresses
// (e.g., "192.168.1.42" -> "192.168.*.*", "2001:db8:85a3::1" -> "2001:db8::*").
func IP(s string) string {
	trimmed := strings.TrimSpace(s)
	var stack [32]byte
	if addr, err := netip.ParseAddr(trimmed); err == nil {
		return string(appendMaskedAddr(stack[:0], addr))
	}
	if ap, err := netip.ParseAddrPort(trimmed); err == nil {
		addr := ap.Addr().Unmap()
		buf := stack[:0]
		if addr.Is6() {
			buf = append(buf, '[')
			buf = appendMaskedAddr(buf, addr)
			buf = append(buf, ']', ':')
		} else {
			buf = appendMaskedAddr(buf, addr)
			buf = append(buf, ':')
		}
		buf = strconv.AppendUint(buf, uint64(ap.Port()), 10)
		return string(buf)
	}
	return DefaultPlaceholder
}

// URL masks userinfo credentials, query parameter values, and fragments in
// URLs and database DSNs (e.g., "postgres://u:p@db:5432/app?k=v" ->
// "postgres://***@db:5432/app?k=***"). For URLs carrying secrets in path
// segments (such as Slack webhooks or Telegram bot URLs), use [RuleFull] or
// [Token] instead.
func URL(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return DefaultPlaceholder
	}

	hasUser := u.User != nil
	u.User = nil

	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(u.Scheme)
	b.WriteString("://")
	if hasUser {
		b.WriteString(DefaultPlaceholder)
		b.WriteByte('@')
	}
	b.WriteString(u.Host)
	b.WriteString(u.EscapedPath())
	if u.RawQuery != "" {
		b.WriteByte('?')
		writeMaskedQuery(&b, u.RawQuery)
	}
	if u.Fragment != "" {
		b.WriteByte('#')
		b.WriteString(DefaultPlaceholder)
	}
	return b.String()
}

// ID masks government and identity numbers (CCCD, passport, tax ID),
// keeping the first 2 and last 3 alphanumeric characters while preserving
// separators (e.g., "079201012345" -> "07*******345").
func ID(s string) string {
	trimmed := strings.TrimSpace(s)
	n := countAlnumRunes(trimmed)
	switch {
	case n <= 4:
		return DefaultPlaceholder
	case n <= 7:
		return maskAlnumRunes(trimmed, n, 0, 3)
	default:
		return maskAlnumRunes(trimmed, n, 2, 3)
	}
}

// Address masks street, apartment, building, and ward details according to
// HIPAA Safe Harbor / GDPR coarse-geography principles, keeping only the last
// comma-separated region (city, state, or country) and truncating postal/ZIP
// codes of 5+ digits (including US ZIP+4 suffixes) to their first 3 digits
// (e.g., "123 Lê Lợi, P. Bến Nghé, Q. 1, TP. Hồ Chí Minh" -> "***, TP. Hồ Chí Minh",
// "1600 Amphitheater Pkwy, Mountain View, CA 94105-1234" -> "***, CA 941**-****").
// Single-segment addresses, bare postal codes, and street-last reversed
// addresses starting with a house number fail closed to [DefaultPlaceholder].
func Address(s string) string {
	trimmed := strings.TrimSpace(s)
	idx := strings.LastIndexByte(trimmed, ',')
	if idx <= 0 {
		return DefaultPlaceholder
	}
	tail := strings.TrimSpace(trimmed[idx+1:])
	if !containsLetter(tail) || (tail[0] >= '0' && tail[0] <= '9') {
		return DefaultPlaceholder
	}
	need := len(DefaultPlaceholder) + 2 + len(tail)
	var stack [64]byte
	var buf []byte
	if need <= len(stack) {
		buf = stack[:0]
	} else {
		buf = make([]byte, 0, need)
	}
	buf = append(buf, DefaultPlaceholder...)
	buf = append(buf, ',', ' ')
	buf = appendMaskedPostalCodes(buf, tail)
	return string(buf)
}

// SSN masks US Social Security Numbers per SSA / IRS / NIST standards,
// retaining only the last 4 digits while preserving separators
// (e.g., "123-45-6789" -> "***-**-6789", "123456789" -> "*****6789").
func SSN(s string) string {
	trimmed := strings.TrimSpace(s)
	digits := countASCIIDigits(trimmed)
	if digits <= 4 {
		return DefaultPlaceholder
	}
	return maskASCIIDigits(trimmed, digits, 0, 4)
}

// IBAN masks International Bank Account Numbers per ISO 13616 / SEPA
// guidelines (minimum valid length 15 alphanumeric characters), keeping the
// 2-letter country code, 2 check digits, and last 4 ASCII alphanumeric
// characters while preserving grouping spaces
// (e.g., "DE89 3704 0044 0532 0130 00" -> "DE89 **** **** **** **30 00").
func IBAN(s string) string {
	trimmed := strings.TrimSpace(s)
	n := countASCIIAlnum(trimmed)
	if n < 15 {
		return DefaultPlaceholder
	}
	return maskASCIIAlnum(trimmed, n, 4, 4)
}

// DOB masks dates of birth per HIPAA Safe Harbor (45 CFR §164.514) and ISO 8601,
// retaining only the 4-digit birth year and masking month, day, and any time
// component (e.g., "1995-08-24" -> "1995-**-**", "24/08/1995" -> "**/**/1995").
func DOB(s string) string {
	trimmed := strings.TrimSpace(s)
	if datePart, _, hasTime := strings.Cut(trimmed, "T"); hasTime {
		trimmed = datePart
	} else if datePart, _, hasSpace := strings.Cut(trimmed, " "); hasSpace {
		trimmed = datePart
	}

	sep := findDateSep(trimmed)
	if sep == 0 {
		return DefaultPlaceholder
	}
	p1, rest, _ := cutByte(trimmed, sep)
	p2, p3, ok2 := cutByte(rest, sep)
	if !ok2 {
		return DefaultPlaceholder
	}

	var out [10]byte
	switch {
	case isValidYear(p1) && isValidMonth(p2) && isValidDay(p3):
		copy(out[:4], p1)
		out[4], out[5], out[6], out[7], out[8], out[9] = sep, '*', '*', sep, '*', '*'
		return string(out[:])
	case isValidDayOrMonthPair(p1, p2) && isValidYear(p3):
		out[0], out[1], out[2], out[3], out[4], out[5] = '*', '*', sep, '*', '*', sep
		copy(out[6:], p3)
		return string(out[:])
	default:
		return DefaultPlaceholder
	}
}

// MAC masks IEEE 802 hardware addresses (EUI-48 / EUI-64), preserving the
// 24-bit vendor OUI (first 3 octets) and masking device-identifying NIC octets
// (e.g., "00:1A:2B:3C:4D:5E" -> "00:1A:2B:**:**:**",
// "00-1A-2B-3C-4D-5E" -> "00-1A-2B-**-**-**",
// "001a.2b3c.4d5e" -> "001a.2b**.****").
func MAC(s string) string {
	trimmed := strings.TrimSpace(s)
	if isValidColonOrHyphenMAC(trimmed) {
		var stack [24]byte
		buf := stack[:len(trimmed)]
		copy(buf[:9], trimmed[:9])
		for i := 9; i < len(trimmed); i++ {
			c := trimmed[i]
			if c == ':' || c == '-' {
				buf[i] = c
			} else {
				buf[i] = '*'
			}
		}
		return string(buf)
	}
	if isValidCiscoMAC(trimmed) {
		var stack [20]byte
		buf := stack[:len(trimmed)]
		copy(buf[:7], trimmed[:7])
		for i := 7; i < len(trimmed); i++ {
			if trimmed[i] == '.' {
				buf[i] = '.'
			} else {
				buf[i] = '*'
			}
		}
		return string(buf)
	}
	return DefaultPlaceholder
}

// First4 keeps the first 4 runes of s and replaces the rest with '*'.
// Strings of 4 runes or fewer return [DefaultPlaceholder].
func First4(s string) string {
	return Keep(s, 4, 0)
}

// Last4 masks all characters of s except the last 4 runes.
// Strings of 4 runes or fewer return [DefaultPlaceholder].
func Last4(s string) string {
	return Keep(s, 0, 4)
}

// Keep retains the first keepHead runes and last keepTail runes of s, replacing
// intermediate runes with '*'. If keepHead < 0, keepTail < 0, both are zero,
// or s has at most keepHead+keepTail runes, [DefaultPlaceholder] is returned.
func Keep(s string, keepHead, keepTail int) string {
	if keepHead < 0 || keepTail < 0 || (keepHead == 0 && keepTail == 0) {
		return DefaultPlaceholder
	}
	totalRunes := utf8.RuneCountInString(s)
	if totalRunes <= keepHead+keepTail {
		return DefaultPlaceholder
	}
	headEnd := runeByteOffsetFromStart(s, keepHead)
	tailStart := runeByteOffsetFromEnd(s, keepTail)
	stars := totalRunes - keepHead - keepTail

	need := headEnd + stars + (len(s) - tailStart)
	var stack [64]byte
	var buf []byte
	if need <= len(stack) {
		buf = stack[:0]
	} else {
		buf = make([]byte, 0, need)
	}
	buf = append(buf, s[:headEnd]...)
	for range stars {
		buf = append(buf, '*')
	}
	buf = append(buf, s[tailStart:]...)
	return string(buf)
}

// Hash returns a deterministic, irreversible SHA-256 pseudonym prefixed with
// "sha256:" (first 16 hex chars) for correlating anonymized values across logs
// or analytics. For low-entropy inputs such as phone numbers, prefer [HMAC].
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	var out [23]byte
	copy(out[:7], "sha256:")
	hex.Encode(out[7:], sum[:8])
	return string(out[:])
}

// HMAC returns a deterministic, salted HMAC-SHA256 pseudonym prefixed with
// "hmac:" (first 16 hex chars), resisting rainbow-table reversal on low-entropy
// PII such as phone numbers or national IDs.
func HMAC(s, salt string) string {
	mac := hmac.New(sha256.New, []byte(salt))
	_, _ = mac.Write([]byte(s))
	var sum [sha256.Size]byte
	mac.Sum(sum[:0])
	var out [21]byte
	copy(out[:5], "hmac:")
	hex.Encode(out[5:], sum[:8])
	return string(out[:])
}

// Encrypt encrypts plaintext with AES-GCM using a 16-, 24-, or 32-byte key and
// returns standard base64(nonce || ciphertext). Use [Decrypt] to recover plaintext.
func Encrypt(plaintext, key string) (string, error) {
	return encryptBytes([]byte(plaintext), key)
}

// Decrypt decrypts a base64-encoded AES-GCM value produced by [Encrypt] or a
// [Masker] configured with [WithKey].
func Decrypt(encoded, key string) (string, error) {
	aesGCM, err := getOrCreateAEAD(key)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}
	nonceSize := aesGCM.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("%w: length %d shorter than nonce size %d", ErrInvalidCiphertext, len(raw), nonceSize)
	}
	plain, err := aesGCM.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrDecryptFailed, err)
	}
	return string(plain), nil
}

func encryptBytes(plain []byte, key string) (string, error) {
	aesGCM, err := getOrCreateAEAD(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	// crypto/rand.Read is guaranteed to fill nonce completely without error in Go 1.24+.
	_, _ = rand.Read(nonce)
	ciphertext := aesGCM.Seal(nonce, nonce, plain, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func validateKey(key string) error {
	switch len(key) {
	case 16, 24, 32:
		return nil
	case 0:
		return fmt.Errorf("%w: key is required", ErrInvalidKey)
	default:
		return fmt.Errorf("%w: length %d (must be 16, 24, or 32 bytes)", ErrInvalidKey, len(key))
	}
}

func getOrCreateAEAD(key string) (cipher.AEAD, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	keyHash := sha256.Sum256([]byte(key))
	if v, ok := aeadCache.Load(keyHash); ok {
		return v.(cipher.AEAD), nil
	}

	// validateKey guarantees a valid 16-, 24-, or 32-byte AES key (block size is always 16).
	block, _ := aes.NewCipher([]byte(key))
	aesGCM, _ := cipher.NewGCM(block)
	aeadCache.Store(keyHash, aesGCM)
	return aesGCM, nil
}

func isAuthScheme(scheme string) bool {
	return strings.EqualFold(scheme, "Bearer") ||
		strings.EqualFold(scheme, "Basic") ||
		strings.EqualFold(scheme, "Token") ||
		strings.EqualFold(scheme, "ApiKey")
}

func appendMaskedAddr(buf []byte, addr netip.Addr) []byte {
	addr = addr.Unmap()
	if addr.Is4() {
		b := addr.As4()
		buf = strconv.AppendInt(buf, int64(b[0]), 10)
		buf = append(buf, '.')
		buf = strconv.AppendInt(buf, int64(b[1]), 10)
		return append(buf, '.', '*', '.', '*')
	}
	b := addr.As16()
	buf = strconv.AppendUint(buf, uint64(binary.BigEndian.Uint16(b[0:2])), 16)
	buf = append(buf, ':')
	buf = strconv.AppendUint(buf, uint64(binary.BigEndian.Uint16(b[2:4])), 16)
	return append(buf, ':', ':', '*')
}

func writeMaskedQuery(b *strings.Builder, rawQuery string) {
	first := true
	for part := range strings.SplitSeq(rawQuery, "&") {
		if !first {
			b.WriteByte('&')
		}
		first = false
		key, _, hasEq := strings.Cut(part, "=")
		if !hasEq || key == "" {
			b.WriteString(DefaultPlaceholder)
			continue
		}
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(DefaultPlaceholder)
	}
}

func countASCIIDigits(s string) int {
	n := 0
	for i := range len(s) {
		if s[i] >= '0' && s[i] <= '9' {
			n++
		}
	}
	return n
}

func maskASCIIDigits(s string, total, keepHead, keepTail int) string {
	var stack [32]byte
	var buf []byte
	if len(s) <= len(stack) {
		buf = stack[:len(s)]
	} else {
		buf = make([]byte, len(s))
	}
	seen := 0
	tailStart := total - keepTail
	for i := range len(s) {
		c := s[i]
		if c >= '0' && c <= '9' {
			if seen >= keepHead && seen < tailStart {
				c = '*'
			}
			seen++
		}
		buf[i] = c
	}
	return string(buf)
}

func isASCIIAlnum(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func countASCIIAlnum(s string) int {
	n := 0
	for i := range len(s) {
		if isASCIIAlnum(s[i]) {
			n++
		}
	}
	return n
}

func maskASCIIAlnum(s string, total, keepHead, keepTail int) string {
	var stack [48]byte
	var buf []byte
	if len(s) <= len(stack) {
		buf = stack[:len(s)]
	} else {
		buf = make([]byte, len(s))
	}
	seen := 0
	tailStart := total - keepTail
	for i := range len(s) {
		c := s[i]
		if isASCIIAlnum(c) {
			if seen >= keepHead && seen < tailStart {
				c = '*'
			}
			seen++
		}
		buf[i] = c
	}
	return string(buf)
}

func isAlnumRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func countAlnumRunes(s string) int {
	n := 0
	for _, r := range s {
		if isAlnumRune(r) {
			n++
		}
	}
	return n
}

func maskAlnumRunes(s string, total, keepHead, keepTail int) string {
	var stack [32]byte
	var buf []byte
	if len(s) <= len(stack) {
		buf = stack[:0]
	} else {
		buf = make([]byte, 0, len(s))
	}
	seen := 0
	tailStart := total - keepTail
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if isAlnumRune(r) {
			if seen < keepHead || seen >= tailStart {
				buf = append(buf, s[i:i+size]...)
			} else {
				buf = append(buf, '*')
			}
			seen++
		} else {
			buf = append(buf, s[i:i+size]...)
		}
		i += size
	}
	return string(buf)
}

func runeByteOffsetFromStart(s string, count int) int {
	off := 0
	for range count {
		_, size := utf8.DecodeRuneInString(s[off:])
		off += size
	}
	return off
}

func runeByteOffsetFromEnd(s string, count int) int {
	off := len(s)
	for range count {
		_, size := utf8.DecodeLastRuneInString(s[:off])
		off -= size
	}
	return off
}

func containsLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// appendMaskedPostalCodes truncates any contiguous run of 5+ ASCII digits in s
// to its first 3 digits, also masking an attached US ZIP+4 suffix (-NNNN)
// (HIPAA Safe Harbor ZIP masking, e.g., "CA 94105-1234" -> "CA 941**-****").
func appendMaskedPostalCodes(buf []byte, s string) []byte {
	for i := 0; i < len(s); {
		if s[i] < '0' || s[i] > '9' {
			buf = append(buf, s[i])
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j-i >= 5 {
			buf = append(buf, s[i:i+3]...)
			for range j - i - 3 {
				buf = append(buf, '*')
			}
			// Mask optional US ZIP+4 delivery-route suffix (e.g., "-1234" -> "-****").
			if j+5 <= len(s) && s[j] == '-' && isASCIIDigitRun(s[j+1:j+5]) {
				buf = append(buf, '-', '*', '*', '*', '*')
				j += 5
			}
		} else {
			buf = append(buf, s[i:j]...)
		}
		i = j
	}
	return buf
}

func isASCIIDigitRun(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func findDateSep(s string) byte {
	for _, sep := range [3]byte{'-', '/', '.'} {
		if strings.IndexByte(s, sep) > 0 {
			return sep
		}
	}
	return 0
}

func cutByte(s string, sep byte) (before, after string, found bool) {
	i := strings.IndexByte(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+1:], true
}

func parseSmallDigits(s string, minLen, maxLen int) (int, bool) {
	if len(s) < minLen || len(s) > maxLen {
		return 0, false
	}
	val := 0
	for i := range len(s) {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		val = val*10 + int(c-'0')
	}
	return val, true
}

func isValidYear(s string) bool {
	y, ok := parseSmallDigits(s, 4, 4)
	return ok && y >= 1000
}

func isValidMonth(s string) bool {
	m, ok := parseSmallDigits(s, 1, 2)
	return ok && m >= 1 && m <= 12
}

func isValidDay(s string) bool {
	d, ok := parseSmallDigits(s, 1, 2)
	return ok && d >= 1 && d <= 31
}

func isValidDayOrMonthPair(a, b string) bool {
	va, okA := parseSmallDigits(a, 1, 2)
	vb, okB := parseSmallDigits(b, 1, 2)
	if !okA || !okB || va < 1 || va > 31 || vb < 1 || vb > 31 {
		return false
	}
	return va <= 12 || vb <= 12
}

func isHexByte(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isValidColonOrHyphenMAC(s string) bool {
	if len(s) != 17 && len(s) != 23 {
		return false
	}
	sep := s[2]
	if sep != ':' && sep != '-' {
		return false
	}
	for i := range len(s) {
		if i%3 == 2 {
			if s[i] != sep {
				return false
			}
			continue
		}
		if !isHexByte(s[i]) {
			return false
		}
	}
	return true
}

func isValidCiscoMAC(s string) bool {
	if len(s) != 14 && len(s) != 19 {
		return false
	}
	for i := range len(s) {
		if i%5 == 4 {
			if s[i] != '.' {
				return false
			}
			continue
		}
		if !isHexByte(s[i]) {
			return false
		}
	}
	return true
}
