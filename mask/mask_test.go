// Copyright (c) 2026 WhatLabs

package mask_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/whatlabs/what-sdk-go/mask"
)

func TestStringMaskers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		// Phone
		{"phone E164", mask.Phone, "+84901234567", "+84******567"},
		{"phone E164 spaced", mask.Phone, "+84 901 234 567", "+84 *** *** 567"},
		{"phone local 10", mask.Phone, "0901234567", "090****567"},
		{"phone local 8", mask.Phone, "91234567", "91****67"},
		{"phone local 7", mask.Phone, "1234567", "12***67"},
		{"phone short 6", mask.Phone, "123456", "****56"},
		{"phone too short", mask.Phone, "1234", "***"},
		{"phone empty", mask.Phone, "", "***"},
		{"phone long formatted", mask.Phone, "+84 (000) 901-234-5678 ext. 999999999", "+84 (***) ***-***-**** ext. ******999"},

		// Email
		{"email standard", mask.Email, "alice@example.com", "a***@example.com"},
		{"email trimmed", mask.Email, "  alice@example.com  ", "a***@example.com"},
		{"email quoted at", mask.Email, `"john@doe"@example.com`, `"***@example.com`},
		{"email unicode", mask.Email, "ánh@company.vn", "á***@company.vn"},
		{"email long domain", mask.Email, "alice@" + strings.Repeat("sub.", 16) + "example.com", "a***@" + strings.Repeat("sub.", 16) + "example.com"},
		{"email no at", mask.Email, "invalid", "***"},
		{"email empty local", mask.Email, "@example.com", "***"},
		{"email empty domain", mask.Email, "alice@", "***"},

		// Card
		{"card 16 plain", mask.Card, "4111111111111234", "411111******1234"},
		{"card 16 hyphen", mask.Card, "4111-1111-1111-1234", "4111-11**-****-1234"},
		{"card 16 spaced", mask.Card, "4111 1111 1111 1234", "4111 11** **** 1234"},
		{"card 14 min bin", mask.Card, "12345678901234", "123456****1234"},
		{"card 12 short", mask.Card, "123456789012", "********9012"},
		{"card short 8", mask.Card, "1234-5678", "****-5678"},
		{"card too short", mask.Card, "1234", "***"},

		// Token
		{"token api key", mask.Token, "sk_live_51NxYzAbCdEf1234", "sk_l***1234"},
		{"token bearer", mask.Token, "Bearer eyJhbGciOiJIUzI1NiJ9.sig99", "Bearer eyJh***ig99"},
		{"token basic", mask.Token, "Basic dXNlcjpwYXNzd29yZA==", "Basic dXNl***ZA=="},
		{"token apikey", mask.Token, "ApiKey abcdefghijkl", "ApiKey abcd***ijkl"},
		{"token long unicode", mask.Token, "Bearer " + strings.Repeat("😀", 20), "Bearer 😀😀😀😀***😀😀😀😀"},
		{"token scheme short", mask.Token, "Token tiny", "Token ***"},
		{"token short 11", mask.Token, "12345678901", "***"},
		{"token min 12", mask.Token, "123456789012", "1234***9012"},
		{"token short 8", mask.Token, "12345678", "***"},

		// Name
		{"name vietnamese", mask.Name, "Nguyễn Văn An", "N*** V*** A***"},
		{"name english", mask.Name, "Alice Smith", "A*** S***"},
		{"name single", mask.Name, "Alice", "A***"},
		{"name blank", mask.Name, "   ", "***"},

		// IP
		{"ip v4", mask.IP, "192.168.1.42", "192.168.*.*"},
		{"ip v4 port", mask.IP, "192.168.1.42:8080", "192.168.*.*:8080"},
		{"ip v4-mapped v6", mask.IP, "::ffff:10.0.1.5", "10.0.*.*"},
		{"ip v6", mask.IP, "2001:db8:85a3::8a2e:370:7334", "2001:db8::*"},
		{"ip v6 port", mask.IP, "[2001:db8:85a3::1]:443", "[2001:db8::*]:443"},
		{"ip invalid", mask.IP, "not-an-ip", "***"},

		// URL
		{"url postgres dsn", mask.URL, "postgres://admin:secret@db.internal:5432/app?sslmode=require&password=123", "postgres://***@db.internal:5432/app?sslmode=***&password=***"},
		{"url query bare+frag", mask.URL, "https://user:pass@api.example.com/v1?token=abc&bare&=val#frag", "https://***@api.example.com/v1?token=***&***&***#***"},
		{"url public", mask.URL, "https://example.com/health", "https://example.com/health"},
		{"url opaque", mask.URL, "mailto:alice@example.com", "***"},
		{"url invalid", mask.URL, "://bad", "***"},

		// ID
		{"id cccd 12", mask.ID, "079201012345", "07*******345"},
		{"id ssn-like", mask.ID, "123-45-6789", "12*-**-*789"},
		{"id long", mask.ID, "AB-" + strings.Repeat("12345", 8) + "-XYZ", "AB-" + strings.Repeat("*****", 8) + "-XYZ"},
		{"id short 6", mask.ID, "A12345", "***345"},
		{"id too short", mask.ID, "AB12", "***"},

		// Address (HIPAA Safe Harbor / GDPR coarse geography)
		{"address vietnam", mask.Address, "123 Lê Lợi, P. Bến Nghé, Q. 1, TP. Hồ Chí Minh", "***, TP. Hồ Chí Minh"},
		{"address us zip", mask.Address, "1600 Amphitheater Pkwy, Mountain View, CA 94105", "***, CA 941**"},
		{"address us zip+4", mask.Address, "1 Main St, Springfield, IL 62704-1234", "***, IL 627**-****"},
		{"address non-digit hyphen", mask.Address, "1 Main St, CA 94105-abcd", "***, CA 941**-abcd"},
		{"address apt protected", mask.Address, "123 Main St, Apt 4B, New York", "***, New York"},
		{"address short number preserved", mask.Address, "123 Main St, District 1", "***, District 1"},
		{"address long tail", mask.Address, "123 Main St, " + strings.Repeat("Region ", 10) + "700000", "***, " + strings.Repeat("Region ", 10) + "700***"},
		{"address reversed house-last", mask.Address, "TP. Hồ Chí Minh, Q. 1, 123 Lê Lợi", "***"},
		{"address no comma", mask.Address, "123 Nguyen Hue Street", "***"},
		{"address bare zip tail", mask.Address, "123 Main St, 94105", "***"},

		// SSN (US SSA / IRS / NIST)
		{"ssn hyphen", mask.SSN, "123-45-6789", "***-**-6789"},
		{"ssn plain", mask.SSN, "123456789", "*****6789"},
		{"ssn short", mask.SSN, "6789", "***"},

		// IBAN (ISO 13616 / SEPA)
		{"iban de spaced", mask.IBAN, "DE89 3704 0044 0532 0130 00", "DE89 **** **** **** **30 00"},
		{"iban gb plain", mask.IBAN, "GB29NWBK60161331926819", "GB29**************6819"},
		{"iban min 15", mask.IBAN, "NO93 8601 1117 947", "NO93 **** ***7 947"},
		{"iban long", mask.IBAN, "DE89 " + strings.Repeat("1234 ", 10) + "9999", "DE89 " + strings.Repeat("**** ", 10) + "9999"},
		{"iban short 14", mask.IBAN, "DE893704004405", "***"},
		{"iban short 8", mask.IBAN, "DE893704", "***"},

		// DOB (HIPAA Safe Harbor / ISO 8601)
		{"dob iso", mask.DOB, "1995-08-24", "1995-**-**"},
		{"dob rfc3339", mask.DOB, "1995-08-24T00:00:00Z", "1995-**-**"},
		{"dob space time", mask.DOB, "1995-08-24 10:20:30", "1995-**-**"},
		{"dob ymd slash", mask.DOB, "1995/08/24", "1995/**/**"},
		{"dob dmy slash", mask.DOB, "24/08/1995", "**/**/1995"},
		{"dob mdy slash", mask.DOB, "08/24/1995", "**/**/1995"},
		{"dob dmy dot", mask.DOB, "24.08.1995", "**.**.1995"},
		{"dob no sep", mask.DOB, "19950824", "***"},
		{"dob two parts", mask.DOB, "1995-08", "***"},
		{"dob invalid alpha", mask.DOB, "abcd-08-24", "***"},
		{"dob invalid bad len", mask.DOB, "1995-008-24", "***"},
		{"dob invalid month 13", mask.DOB, "1995-13-24", "***"},
		{"dob invalid day 32", mask.DOB, "1995-08-32", "***"},
		{"dob invalid year 0000", mask.DOB, "0000-08-24", "***"},
		{"dob invalid dmy both >12", mask.DOB, "25/25/1995", "***"},
		{"dob invalid dmy zero", mask.DOB, "00/08/1995", "***"},

		// MAC (IEEE 802 OUI preservation)
		{"mac colon", mask.MAC, "00:1A:2B:3C:4D:5E", "00:1A:2B:**:**:**"},
		{"mac hyphen", mask.MAC, "00-1A-2B-3C-4D-5E", "00-1A-2B-**-**-**"},
		{"mac cisco dot", mask.MAC, "001a.2b3c.4d5e", "001a.2b**.****"},
		{"mac cisco eui64", mask.MAC, "001a.2b3c.4d5e.6f70", "001a.2b**.****.****"},
		{"mac eui64", mask.MAC, "00:1A:2B:FF:FE:3C:4D:5E", "00:1A:2B:**:**:**:**:**"},
		{"mac invalid", mask.MAC, "not-a-mac", "***"},
		{"mac invalid sep", mask.MAC, "00/1A/2B/3C/4D/5E", "***"},
		{"mac mixed sep", mask.MAC, "00:1A-2B:3C:4D:5E", "***"},
		{"mac non-hex", mask.MAC, "00:1A:2B:3C:4D:ZZ", "***"},
		{"mac cisco bad sep", mask.MAC, "001a:2b3c.4d5e", "***"},
		{"mac cisco non-hex", mask.MAC, "001a.2b3c.zzzz", "***"},

		// First4 / Last4
		{"first4", mask.First4, "ABCD123456", "ABCD******"},
		{"first4 long", mask.First4, "ABCD" + strings.Repeat("9", 70), "ABCD" + strings.Repeat("*", 70)},
		{"first4 short", mask.First4, "1234", "***"},
		{"last4", mask.Last4, "4111111111111234", "************1234"},
		{"last4 short", mask.Last4, "9876", "***"},
	}

	for _, tc := range tests {
		if got := tc.fn(tc.in); got != tc.want {
			t.Errorf("%s(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestKeepAndApply(t *testing.T) {
	t.Parallel()

	if got := mask.Keep("VN1234567890", 2, 4); got != "VN******7890" {
		t.Errorf("Keep(2,4) = %q, want VN******7890", got)
	}
	for _, tc := range []struct {
		in         string
		head, tail int
	}{
		{"abcdef", -1, 2},
		{"abcdef", 2, -1},
		{"abcdef", 0, 0},
		{"abc", 2, 2},
	} {
		if got := mask.Keep(tc.in, tc.head, tc.tail); got != mask.DefaultPlaceholder {
			t.Errorf("Keep(%q, %d, %d) = %q, want %q", tc.in, tc.head, tc.tail, got, mask.DefaultPlaceholder)
		}
	}

	applyTests := []struct {
		val, rule, want string
	}{
		{"secret", mask.RuleOmit, ""},
		{"secret", mask.RuleFull, "***"},
		{"secret", "", "***"},
		{"secret", "unknown", "***"},
		{"+84901234567", mask.RulePhone, "+84******567"},
		{"+84901234567", "mask:phone", "+84******567"},
		{"alice@example.com", mask.RuleEmail, "a***@example.com"},
		{"4111-1111-1111-1234", mask.RuleCard, "4111-11**-****-1234"},
		{"sk_live_51NxYzAbCdEf1234", mask.RuleToken, "sk_l***1234"},
		{"Nguyễn Văn An", mask.RuleName, "N*** V*** A***"},
		{"192.168.1.42", mask.RuleIP, "192.168.*.*"},
		{"https://u:p@example.com/a", mask.RuleURL, "https://***@example.com/a"},
		{"079201012345", mask.RuleID, "07*******345"},
		{"123 Lê Lợi, Q. 1, TP. Hồ Chí Minh", mask.RuleAddress, "***, TP. Hồ Chí Minh"},
		{"123-45-6789", mask.RuleSSN, "***-**-6789"},
		{"DE89 3704 0044 0532 0130 00", mask.RuleIBAN, "DE89 **** **** **** **30 00"},
		{"1995-08-24", mask.RuleDOB, "1995-**-**"},
		{"00:1A:2B:3C:4D:5E", mask.RuleMAC, "00:1A:2B:**:**:**"},
		{"ABCD123456", mask.RuleFirst4, "ABCD******"},
		{"ABCD123456", mask.RuleLast4, "******3456"},
		{"VN1234567890", "keep:2,4", "VN******7890"},
		{"VN1234567890", "mask:keep:2,4", "VN******7890"},
		{"VN1234567890", "keep:bad", "***"},
		{"VN1234567890", "keep:0,0", "***"},
		{"VN1234567890", "keep:-1,2", "***"},
	}
	for _, tc := range applyTests {
		if got := mask.Apply(tc.val, tc.rule); got != tc.want {
			t.Errorf("Apply(%q, %q) = %q, want %q", tc.val, tc.rule, got, tc.want)
		}
	}
}

func TestEncryptDecrypt(t *testing.T) {
	t.Parallel()

	for _, key := range []string{
		"0123456789abcdef",                 // AES-128
		"0123456789abcdef01234567",         // AES-192
		"0123456789abcdef0123456789abcdef", // AES-256
	} {
		enc, err := mask.Encrypt("top-secret-token", key)
		if err != nil {
			t.Fatalf("Encrypt(len=%d) error = %v", len(key), err)
		}
		if enc == "top-secret-token" || enc == "***" {
			t.Fatalf("Encrypt() returned unencrypted value %q", enc)
		}
		plain, err := mask.Decrypt(enc, key)
		if err != nil {
			t.Fatalf("Decrypt(len=%d) error = %v", len(key), err)
		}
		if plain != "top-secret-token" {
			t.Errorf("Decrypt() = %q, want top-secret-token", plain)
		}
	}

	// Error cases with sentinel error checks (errors.Is)
	if _, err := mask.Encrypt("x", ""); !errors.Is(err, mask.ErrInvalidKey) {
		t.Errorf("Encrypt(empty key) error = %v, want ErrInvalidKey", err)
	}
	if _, err := mask.Encrypt("x", "short"); !errors.Is(err, mask.ErrInvalidKey) {
		t.Errorf("Encrypt(short key) error = %v, want ErrInvalidKey", err)
	}

	const key = "0123456789abcdef"
	enc, _ := mask.Encrypt("payload", key)
	for _, tc := range []struct {
		name     string
		enc, key string
		wantErr  error
	}{
		{"empty key", enc, "", mask.ErrInvalidKey},
		{"bad key len", enc, "short", mask.ErrInvalidKey},
		{"bad base64", "%%%invalid%%%", key, mask.ErrInvalidCiphertext},
		{"short raw", "YWJj", key, mask.ErrInvalidCiphertext},
		{"wrong key", enc, "fedcba9876543210", mask.ErrDecryptFailed},
	} {
		if _, err := mask.Decrypt(tc.enc, tc.key); !errors.Is(err, tc.wantErr) {
			t.Errorf("Decrypt(%s) error = %v, want %v", tc.name, err, tc.wantErr)
		}
	}
}

func TestMaskerOptionsValidation(t *testing.T) {
	t.Parallel()

	// Valid full configuration including nil option ignored
	m, err := mask.New(
		nil,
		mask.WithPlaceholder("[REDACTED]"),
		mask.WithKey(""),
		mask.WithKey("0123456789abcdef"),
		mask.WithTagNames("log", "mask"),
		mask.WithMaxDepth(16),
		mask.WithCustomRule("upper_last2", func(v string) string {
			if len(v) <= 2 {
				return "[REDACTED]"
			}
			return "XX" + strings.ToUpper(v[len(v)-2:])
		}),
	)
	if err != nil {
		t.Fatalf("New() unexpected error = %v", err)
	}
	if got := m.Apply("hello", "upper_last2"); got != "XXLO" {
		t.Errorf("custom rule Apply = %q, want XXLO", got)
	}

	// Validation errors (sentinel errors.Is checks)
	badOpts := []struct {
		name    string
		opt     mask.Option
		wantErr error
	}{
		{"empty placeholder", mask.WithPlaceholder(""), mask.ErrInvalidOption},
		{"bad key len (ErrInvalidOption)", mask.WithKey("short"), mask.ErrInvalidOption},
		{"bad key len (ErrInvalidKey)", mask.WithKey("short"), mask.ErrInvalidKey},
		{"no tag names", mask.WithTagNames(), mask.ErrInvalidOption},
		{"empty tag name", mask.WithTagNames("mask", "  "), mask.ErrInvalidOption},
		{"empty custom rule name", mask.WithCustomRule("  ", func(s string) string { return s }), mask.ErrInvalidOption},
		{"reserved custom rule omit", mask.WithCustomRule(mask.RuleOmit, func(s string) string { return s }), mask.ErrInvalidOption},
		{"reserved custom rule full", mask.WithCustomRule(mask.RuleFull, func(s string) string { return s }), mask.ErrInvalidOption},
		{"reserved custom rule mask", mask.WithCustomRule("mask", func(s string) string { return s }), mask.ErrInvalidOption},
		{"reserved custom rule true", mask.WithCustomRule("true", func(s string) string { return s }), mask.ErrInvalidOption},
		{"nil custom rule func", mask.WithCustomRule("x", nil), mask.ErrInvalidOption},
		{"param rule with colon", mask.WithParamRule("a:b", func(v, p string) string { return v }), mask.ErrInvalidOption},
		{"reserved param rule omit", mask.WithParamRule(mask.RuleOmit, func(v, p string) string { return v }), mask.ErrInvalidOption},
		{"reserved param rule full", mask.WithParamRule(mask.RuleFull, func(v, p string) string { return v }), mask.ErrInvalidOption},
		{"non-positive max depth", mask.WithMaxDepth(0), mask.ErrInvalidOption},
	}
	for _, tc := range badOpts {
		if _, err := mask.New(tc.opt); !errors.Is(err, tc.wantErr) {
			t.Errorf("New(%s) error = %v, want %v", tc.name, err, tc.wantErr)
		}
	}
}

func TestSanitize(t *testing.T) {
	t.Parallel()

	type nested struct {
		Secret string `json:"secret" mask:"full"`
		Drop   string `json:"drop" mask:"omit"`
	}
	type profile struct {
		FullName  string    `json:"full_name" mask:"name"`
		Password  string    `json:"password" mask:"omit"`
		Phone     *string   `json:"phone" mask:"phone"`
		NilPhone  *string   `json:"nil_phone" mask:"phone"`
		Email     string    `json:"email" mask:"email"`
		Ignored   string    `json:"-"`
		NoJSONTag string    `json:",omitempty"`
		NumericID int       `json:"numeric_id" mask:"last4"`
		Typo      string    `json:"typo" mask:"typo_rule"`
		unexp     string    // ignored
		At        time.Time `json:"at"`
		Nested    *nested   `json:"nested"`
		NilNested *nested   `json:"nil_nested"`
	}
	type plain struct {
		Label string
		At    time.Time
	}
	type plainCyclic struct {
		Next *plainCyclic
	}
	type nestedOnlyWrapper struct {
		Child *nested `json:"child"`
	}
	type cyclic struct {
		Secret string  `json:"secret" mask:"full"`
		Next   *cyclic `json:"next"`
	}

	now := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)

	// Nil and non-sensitive values (including plain cyclic types) pass through untouched.
	if mask.Sanitize(nil) != nil {
		t.Error("Sanitize(nil) should be nil")
	}
	if m, _ := mask.New(); m.HasSensitiveFields(nil) || m.HasSensitiveFields(reflect.TypeFor[plainCyclic]()) {
		t.Error("HasSensitiveFields(nil / plainCyclic) should be false")
	}
	if w := mask.Sanitize(nestedOnlyWrapper{Child: &nested{Secret: "deep", Drop: "no"}}).(map[string]any); w["child"].(map[string]any)["secret"] != "***" {
		t.Errorf("nestedOnlyWrapper sanitized = %#v", w)
	}
	p := plain{Label: "ok", At: now}
	if got := mask.Sanitize(p); got != p {
		t.Errorf("Sanitize(plain) = %#v, want untouched %#v", got, p)
	}
	if got := mask.Sanitize(now); got != now {
		t.Errorf("Sanitize(time.Time) = %#v, want untouched", got)
	}

	prof := profile{
		FullName:  "Nguyễn Văn An",
		Password:  "pw-123",
		Phone:     new("+84901234567"),
		Email:     "alice@example.com",
		Ignored:   "skip",
		NoJSONTag: "kept",
		NumericID: 12345678,
		Typo:      "must-redact",
		unexp:     "private",
		At:        now,
		Nested:    &nested{Secret: "top-secret", Drop: "never"},
	}

	out := mask.Sanitize(&prof).(map[string]any)
	if out["full_name"] != "N*** V*** A***" ||
		out["phone"] != "+84******567" ||
		out["nil_phone"] != nil ||
		out["email"] != "a***@example.com" ||
		out["NoJSONTag"] != "kept" ||
		out["numeric_id"] != "****5678" ||
		out["typo"] != "***" ||
		out["at"] != now {
		t.Errorf("Sanitize(&prof) = %#v", out)
	}
	if _, ok := out["password"]; ok {
		t.Error("omitted password should not appear in map")
	}
	if _, ok := out["Ignored"]; ok {
		t.Error("json:\"-\" field should not appear in map")
	}
	nMap := out["nested"].(map[string]any)
	if nMap["secret"] != "***" {
		t.Errorf("nested secret = %v, want ***", nMap["secret"])
	}
	if _, ok := nMap["drop"]; ok {
		t.Error("nested omitted field should not appear")
	}
	if out["nil_nested"] != nil {
		t.Errorf("nil_nested = %v, want nil", out["nil_nested"])
	}

	// Containers: slices, arrays, maps, interfaces, nil containers
	var nilSlice []profile
	var nilMap map[string]profile
	var nilPtr *profile
	if mask.Sanitize(nilSlice) != nil || mask.Sanitize(nilMap) != nil || mask.Sanitize(nilPtr) != nil {
		t.Error("nil slice/map/pointer should sanitize to nil")
	}
	seq := mask.Sanitize([]profile{prof}).([]any)
	if seq[0].(map[string]any)["phone"] != "+84******567" {
		t.Errorf("slice element = %#v", seq[0])
	}
	arr := mask.Sanitize([1]profile{prof}).([]any)
	if arr[0].(map[string]any)["email"] != "a***@example.com" {
		t.Errorf("array element = %#v", arr[0])
	}
	mp := mask.Sanitize(map[string]profile{"a": prof}).(map[string]any)
	if mp["a"].(map[string]any)["full_name"] != "N*** V*** A***" {
		t.Errorf("map element = %#v", mp["a"])
	}
	ifSlice := mask.Sanitize([]any{prof, nil, 42, p}).([]any)
	if ifSlice[1] != nil || ifSlice[2] != 42 || ifSlice[3] != p {
		t.Errorf("interface slice = %#v", ifSlice)
	}

	// Cycles and max depth
	c := &cyclic{Secret: "loop"}
	c.Next = c
	cMap := mask.Sanitize(c).(map[string]any)
	if cMap["secret"] != "***" || cMap["next"] != "<cycle>" {
		t.Errorf("cyclic map = %#v", cMap)
	}

	shallow, err := mask.New(mask.WithMaxDepth(2), mask.WithPlaceholder("[DEEP]"))
	if err != nil {
		t.Fatalf("New(WithMaxDepth) error = %v", err)
	}
	deep := &cyclic{Secret: "a", Next: &cyclic{Secret: "b", Next: &cyclic{Secret: "c"}}}
	dMap := shallow.Sanitize(deep).(map[string]any)
	if dMap["next"] != "[DEEP]" {
		t.Errorf("depth-capped value = %#v, want [DEEP]", dMap["next"])
	}
}

func TestStructClone(t *testing.T) {
	t.Parallel()

	type inner struct {
		APIKey string `mask:"token"`
	}
	type dto struct {
		FullName   string           `mask:"name"`
		Password   string           `mask:"omit"`
		Phone      *string          `mask:"phone"`
		NilPhone   *string          `mask:"phone"`
		SecretAny  any              `mask:"full"`
		BadIface   fmt.Stringer     `mask:"full"`
		SecretInt  int              `mask:"full"`
		SecretPtr  *int             `mask:"full"`
		unexp      string           // preserved on clone
		Created    time.Time        // untouched plain struct
		Inner      *inner           // nested pointer
		List       []inner          // slice
		Arr        [1]inner         // array
		Dict       map[string]inner // map
		NilSlice   []inner
		NilMap     map[string]inner
		AnyNested  any
		NilAny     any
		PlainField string
	}
	type plainDTO struct {
		Title string
	}
	type cyclicDTO struct {
		Token string `mask:"full"`
		Next  *cyclicDTO
	}

	// Nil masker falls back to defaultMasker; nil interface & non-sensitive pass through.
	if got := mask.StructWith[any](nil, nil); got != nil {
		t.Errorf("StructWith(nil, nil) = %v, want nil", got)
	}
	if got := mask.Struct(plainDTO{Title: "ok"}); got.Title != "ok" {
		t.Errorf("Struct(plainDTO) = %+v", got)
	}
	var nilDTOPtr *dto
	if got := mask.Struct(nilDTOPtr); got != nil {
		t.Errorf("Struct(nil *dto) = %v, want nil", got)
	}

	now := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	orig := dto{
		FullName:   "Nguyễn Văn An",
		Password:   "super-secret",
		Phone:      new("+84901234567"),
		SecretAny:  "raw-secret",
		BadIface:   now,
		SecretInt:  12345,
		SecretPtr:  new(999),
		unexp:      "internal",
		Created:    now,
		Inner:      &inner{APIKey: "sk_live_51NxYzAbCdEf1234"},
		List:       []inner{{APIKey: "sk_live_51NxYzAbCdEf5678"}},
		Arr:        [1]inner{{APIKey: "sk_live_51NxYzAbCdEf9012"}},
		Dict:       map[string]inner{"k": {APIKey: "sk_live_51NxYzAbCdEf3456"}},
		AnyNested:  inner{APIKey: "sk_live_51NxYzAbCdEf7890"},
		PlainField: "visible",
	}

	cp := mask.Struct(orig)

	// Original must never be mutated.
	if orig.FullName != "Nguyễn Văn An" || orig.Password != "super-secret" || *orig.Phone != "+84901234567" {
		t.Fatal("Struct() mutated original struct or pointer")
	}
	if orig.Inner.APIKey != "sk_live_51NxYzAbCdEf1234" || orig.List[0].APIKey != "sk_live_51NxYzAbCdEf5678" {
		t.Fatal("Struct() mutated original nested values")
	}

	// Verify sanitized clone fields.
	if cp.FullName != "N*** V*** A***" || cp.Password != "" {
		t.Errorf("FullName=%q Password=%q", cp.FullName, cp.Password)
	}
	if cp.Phone == nil || *cp.Phone != "+84******567" || cp.Phone == orig.Phone {
		t.Errorf("Phone = %v, want cloned +84******567", cp.Phone)
	}
	if cp.NilPhone != nil || cp.SecretAny != "***" || cp.BadIface != nil || cp.SecretInt != 0 || cp.SecretPtr != nil {
		t.Errorf("special fields = (%v, %v, %v, %v, %v)", cp.NilPhone, cp.SecretAny, cp.BadIface, cp.SecretInt, cp.SecretPtr)
	}
	if cp.unexp != "internal" || !cp.Created.Equal(now) || cp.PlainField != "visible" {
		t.Errorf("preserved fields mismatch: unexp=%q created=%v plain=%q", cp.unexp, cp.Created, cp.PlainField)
	}
	if cp.Inner.APIKey != "sk_l***1234" || cp.List[0].APIKey != "sk_l***5678" ||
		cp.Arr[0].APIKey != "sk_l***9012" || cp.Dict["k"].APIKey != "sk_l***3456" ||
		cp.AnyNested.(inner).APIKey != "sk_l***7890" {
		t.Errorf("nested masked values = %+v", cp)
	}
	if cp.NilSlice != nil || cp.NilMap != nil || cp.NilAny != nil {
		t.Error("nil nested containers should stay nil")
	}

	// Cyclic pointer clone preserves graph topology without infinite recursion,
	// and max depth stops deep recursion safely.
	cyc := &cyclicDTO{Token: "secret"}
	cyc.Next = cyc
	cycClone := mask.Struct(cyc)
	if cycClone.Token != "***" || cycClone.Next != cycClone || cyc.Token != "secret" {
		t.Errorf("cyclic clone = %+v (orig=%+v)", cycClone, cyc)
	}
	// Max depth fails closed to zero value rather than leaking unmasked plaintext.
	shallow, err := mask.New(mask.WithMaxDepth(1))
	if err != nil {
		t.Fatalf("New(WithMaxDepth(1)) error = %v", err)
	}
	deepDTO := &cyclicDTO{Token: "outer", Next: &cyclicDTO{Token: "inner"}}
	shallowClone := mask.StructWith(shallow, deepDTO)
	if shallowClone == nil || shallowClone.Token != "" || shallowClone.Next != nil {
		t.Errorf("shallow clone (maxDepth=1) must fail closed, got %+v", shallowClone)
	}
	depth2, _ := mask.New(mask.WithMaxDepth(2))
	depth2Clone := mask.StructWith(depth2, deepDTO)
	if depth2Clone == nil || depth2Clone.Token != "***" || depth2Clone.Next != nil {
		t.Errorf("shallow clone (maxDepth=2) must mask outer and zero Next, got %+v", depth2Clone)
	}
}

func TestLogTagCompatibilityAndAESKey(t *testing.T) {
	t.Parallel()

	const key = "0123456789abcdef"
	m, err := mask.New(
		mask.WithTagNames("log", "mask"),
		mask.WithKey(key),
		mask.WithCustomRule("rev", func(s string) string { return "REV:" + mask.Last4(s) }),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	type dualTagged struct {
		LogOmit      string `json:"log_omit" log:"omit" mask:"phone"`
		LogMaskAES   string `json:"log_aes" log:"mask"`
		LogPhone     string `json:"log_phone" log:"mask:phone"`
		LogCustom    string `json:"log_custom" log:"mask:rev"`
		LogUnknown   string `json:"log_unknown" log:"mask:typo"`
		LogUnrelated string `json:"log_unrelated" log:"metadata"`
		MaskFallback string `json:"mask_fallback" mask:"email"`
		BothOverride string `json:"both_override" log:"mask:last4" mask:"first4"`
	}

	in := dualTagged{
		LogOmit:      "+84901234567",
		LogMaskAES:   "aes-secret",
		LogPhone:     "0901234567",
		LogCustom:    "12345678",
		LogUnknown:   "must-encrypt-or-mask",
		LogUnrelated: "kept-visible",
		MaskFallback: "bob@example.com",
		BothOverride: "12345678",
	}

	out := m.Sanitize(in).(map[string]any)
	if _, exists := out["log_omit"]; exists {
		t.Error("log:\"omit\" should take precedence over mask:\"phone\"")
	}
	enc, _ := out["log_aes"].(string)
	plain, err := mask.Decrypt(enc, key)
	if err != nil || plain != "aes-secret" {
		t.Errorf("Decrypt(log_aes) = (%q, %v), want (aes-secret, nil)", plain, err)
	}
	if out["log_phone"] != "090****567" ||
		out["log_custom"] != "REV:****5678" ||
		out["log_unrelated"] != "kept-visible" ||
		out["mask_fallback"] != "b***@example.com" ||
		out["both_override"] != "****5678" {
		t.Errorf("dualTagged sanitized = %#v", out)
	}
	if out["log_unknown"] == "must-encrypt-or-mask" {
		t.Error("unknown log:\"mask:typo\" must fail closed")
	}

	// Verify HasSensitiveFields cache + concurrent safety
	if !m.HasSensitiveFields(reflect.TypeFor[dualTagged]()) {
		t.Error("HasSensitiveFields(dualTagged) = false, want true")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				_ = m.Sanitize(in)
				_ = mask.StructWith(m, in)
			}
		})
	}
	wg.Wait()
}

func TestHashHMACAndSalt(t *testing.T) {
	t.Parallel()

	h1 := mask.Hash("alice@example.com")
	h2 := mask.Hash("alice@example.com")
	if h1 != h2 || !strings.HasPrefix(h1, "sha256:") || len(h1) != len("sha256:")+16 {
		t.Errorf("Hash() = %q", h1)
	}
	if mask.Apply("alice@example.com", mask.RuleHash) != h1 {
		t.Errorf("Apply(hash) = %q, want %q", mask.Apply("alice@example.com", mask.RuleHash), h1)
	}

	m1 := mask.HMAC("0901234567", "pepper-1")
	m2 := mask.HMAC("0901234567", "pepper-2")
	if m1 == m2 || !strings.HasPrefix(m1, "hmac:") || len(m1) != len("hmac:")+16 {
		t.Errorf("HMAC() = (%q, %q)", m1, m2)
	}

	salted, err := mask.New(mask.WithHashSalt("pepper-1"))
	if err != nil {
		t.Fatalf("New(WithHashSalt) error = %v", err)
	}
	if got := salted.Apply("0901234567", mask.RuleHash); got != m1 {
		t.Errorf("salted Apply(hash) = %q, want %q", got, m1)
	}
}

func TestParamRulesKeyRulesAndClone(t *testing.T) {
	t.Parallel()

	base, err := mask.New(
		mask.WithParamRule("pii", func(val, mode string) string {
			if mode == "strict" {
				return "[PII]"
			}
			return "PII:" + mask.Last4(val)
		}),
		mask.WithKeyRules(map[string]string{
			"Password":      mask.RuleOmit,
			"Authorization": mask.RuleToken,
			"Phone":         mask.RulePhone,
			"Secret":        mask.RuleFull,
		}),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// Clone adds an extra rule without mutating base.
	derived, err := base.Clone(
		mask.WithPlaceholder("[HIDDEN]"),
		mask.WithKeyRules(nil), // clears key rules on clone only
	)
	if err != nil {
		t.Fatalf("Clone() error = %v", err)
	}
	if _, err := base.Clone(mask.WithMaxDepth(0)); err == nil {
		t.Error("Clone(bad opt) error = nil, want error")
	}
	if got := derived.Apply("x", "unknown"); got != "[HIDDEN]" {
		t.Errorf("derived placeholder = %q, want [HIDDEN]", got)
	}
	if got := base.Apply("x", "unknown"); got != "***" {
		t.Errorf("base placeholder mutated = %q, want ***", got)
	}

	// Param rule validation errors & key rule validation errors
	for _, tc := range []struct {
		name string
		opt  mask.Option
	}{
		{"empty param rule name", mask.WithParamRule(" ", func(v, p string) string { return v })},
		{"nil param rule fn", mask.WithParamRule("pii", nil)},
		{"empty key in key rules", mask.WithKeyRules(map[string]string{" ": "phone"})},
		{"empty rule in key rules", mask.WithKeyRules(map[string]string{"phone": " "})},
	} {
		if _, err := mask.New(tc.opt); err == nil {
			t.Errorf("New(%s) error = nil, want error", tc.name)
		}
	}

	// Param rule on struct tags
	type doc struct {
		Strict string `json:"strict" mask:"pii:strict"`
		Loose  string `json:"loose"  mask:"pii:last4"`
	}
	d := mask.StructWith(base, doc{Strict: "12345678", Loose: "12345678"})
	if d.Strict != "[PII]" || d.Loose != "PII:****5678" {
		t.Errorf("param rules struct = %+v", d)
	}

	// Map key rules via Sanitize (case-insensitive)
	headers := map[string]any{
		"password":      "pw-secret",
		"authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.1234",
		"PHONE":         "+84901234567",
		"secret":        "top",
		"trace_id":      "tr-1",
	}
	sanitized := base.Sanitize(headers).(map[string]any)
	if _, exists := sanitized["password"]; exists {
		t.Error("password key should be omitted")
	}
	if sanitized["authorization"] != "Bearer eyJh***1234" ||
		sanitized["PHONE"] != "+84******567" ||
		sanitized["secret"] != "***" ||
		sanitized["trace_id"] != "tr-1" {
		t.Errorf("sanitized map = %#v", sanitized)
	}

	// Map key rules via StructWith (type-preserving map[string]string clone)
	strHeaders := map[string]string{
		"Password":      "pw-secret",
		"Authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.1234",
		"X-Trace":       "tr-9",
	}
	clonedHeaders := mask.StructWith(base, strHeaders)
	if strHeaders["Password"] != "pw-secret" {
		t.Fatal("StructWith mutated original map")
	}
	if _, exists := clonedHeaders["Password"]; exists {
		t.Error("cloned map should omit Password")
	}
	if clonedHeaders["Authorization"] != "Bearer eyJh***1234" || clonedHeaders["X-Trace"] != "tr-9" {
		t.Errorf("clonedHeaders = %#v", clonedHeaders)
	}
}

type valRedactor string

func (v valRedactor) Redact() any { return valRedactor("REDACTED:" + mask.Last4(string(v))) }

type convertibleRedactor string

func (convertibleRedactor) Redact() any { return "[REDACTED]" }

type ptrRedactor struct{ Raw string }

func (p *ptrRedactor) Redact() any { return "PTR:" + mask.Last4(p.Raw) }

type nilRedactor struct{}

func (nilRedactor) Redact() any { return nil }

type ptrSliceStringer []string

func (*ptrSliceStringer) String() string { return "secret-slice" }

func TestRedactorInterface(t *testing.T) {
	t.Parallel()

	type container struct {
		Val      valRedactor  `json:"val"`
		Ptr      *ptrRedactor `json:"ptr"`
		NilPtr   *ptrRedactor `json:"nil_ptr"`
		ValOfPtr ptrRedactor  `json:"val_of_ptr"`
		NilRet   nilRedactor  `json:"nil_ret"`
		RawIface mask.Redactor
		NilIface mask.Redactor
		Overrode valRedactor `json:"overrode" mask:"omit"`
	}

	c := container{
		Val:      valRedactor("12345678"),
		Ptr:      &ptrRedactor{Raw: "abcdefgh"},
		ValOfPtr: ptrRedactor{Raw: "87654321"},
		RawIface: valRedactor("99998888"),
		Overrode: valRedactor("drop-me"),
	}

	out := mask.Sanitize(c).(map[string]any)
	if out["val"] != valRedactor("REDACTED:****5678") ||
		out["ptr"] != "PTR:****efgh" ||
		out["nil_ptr"] != nil ||
		out["val_of_ptr"] != "PTR:****4321" ||
		out["nil_ret"] != nil ||
		out["RawIface"] != valRedactor("REDACTED:****8888") ||
		out["NilIface"] != nil {
		t.Errorf("Sanitize(Redactor) = %#v", out)
	}
	if _, exists := out["overrode"]; exists {
		t.Error("explicit mask:\"omit\" should override Redactor")
	}

	// Struct clone with Redactor (assignable, convertible same-kind, nil, and non-assignable fail-closed)
	if got := mask.Struct(valRedactor("12345678")); got != valRedactor("REDACTED:****5678") {
		t.Errorf("Struct(valRedactor) = %q", got)
	}
	if got := mask.Struct(convertibleRedactor("top-secret")); got != convertibleRedactor("[REDACTED]") {
		t.Errorf("Struct(convertibleRedactor) = %q, want [REDACTED]", got)
	}
	if got := mask.Struct(nilRedactor{}); got != (nilRedactor{}) {
		t.Errorf("Struct(nilRedactor) = %+v", got)
	}
	// ptrRedactor.Redact() returns string (incompatible with *ptrRedactor), so Struct fails closed to nil.
	p := &ptrRedactor{Raw: "abcdefgh"}
	if got := mask.Struct(p); got != nil {
		t.Errorf("Struct(*ptrRedactor incompatible) = %+v, want nil (fail closed)", got)
	}
}

func TestGlobalRuleRegistry(t *testing.T) {
	// Not parallel because this modifies global rules and verifies cache invalidation.
	if err := mask.RegisterRule(" ", func(v string) string { return v }); err == nil {
		t.Error("RegisterRule(empty) error = nil, want error")
	}
	if err := mask.RegisterRule("pii", nil); err == nil {
		t.Error("RegisterRule(nil) error = nil, want error")
	}
	if err := mask.RegisterParamRule(" ", func(v, p string) string { return v }); err == nil {
		t.Error("RegisterParamRule(empty) error = nil, want error")
	}
	if err := mask.RegisterParamRule("pii_p", nil); err == nil {
		t.Error("RegisterParamRule(nil) error = nil, want error")
	}

	type record struct {
		Simple string `json:"simple" mask:"ext_pii"`
		Param  string `json:"param"  mask:"ext_lvl:strict"`
	}

	// Warm caches BEFORE registration to verify automatic cache invalidation.
	before := mask.Struct(record{Simple: "12345678", Param: "12345678"})
	if before.Simple != "***" || before.Param != "***" {
		t.Fatalf("before registration = %+v, want fail-closed ***", before)
	}

	if err := mask.RegisterRule("ext_pii", func(v string) string {
		return "EXT:" + mask.Last4(v)
	}); err != nil {
		t.Fatalf("RegisterRule error = %v", err)
	}
	if err := mask.RegisterParamRule("ext_lvl", func(v, p string) string {
		return p + ":" + mask.First4(v)
	}); err != nil {
		t.Fatalf("RegisterParamRule error = %v", err)
	}
	defer func() {
		mask.UnregisterRule("ext_pii")
		mask.UnregisterRule("ext_lvl")
	}()

	after := mask.Struct(record{Simple: "12345678", Param: "12345678"})
	if after.Simple != "EXT:****5678" || after.Param != "strict:1234****" {
		t.Errorf("after registration = %+v", after)
	}
	if got := mask.Apply("12345678", "ext_pii"); got != "EXT:****5678" {
		t.Errorf("Apply(ext_pii) = %q", got)
	}
	if got := mask.Apply("12345678", "ext_lvl:strict"); got != "strict:1234****" {
		t.Errorf("Apply(ext_lvl:strict) = %q", got)
	}

	// Unregister invalidates cache cleanly back to fail-closed "***".
	mask.UnregisterRule("ext_pii")
	mask.UnregisterRule("ext_lvl")
	reverted := mask.Struct(record{Simple: "12345678", Param: "12345678"})
	if reverted.Simple != "***" || reverted.Param != "***" {
		t.Errorf("after UnregisterRule = %+v, want ***", reverted)
	}

	// Sentinel errors for invalid and reserved global registrations
	for _, reserved := range []string{" ", mask.RuleOmit, mask.RuleFull, "mask", "true"} {
		if err := mask.RegisterRule(reserved, func(v string) string { return v }); !errors.Is(err, mask.ErrInvalidRule) {
			t.Errorf("RegisterRule(%q) = %v, want ErrInvalidRule", reserved, err)
		}
		if err := mask.RegisterParamRule(reserved, func(v, p string) string { return v }); !errors.Is(err, mask.ErrInvalidRule) {
			t.Errorf("RegisterParamRule(%q) = %v, want ErrInvalidRule", reserved, err)
		}
	}
	if err := mask.RegisterParamRule("a:b", func(v, p string) string { return v }); !errors.Is(err, mask.ErrInvalidRule) {
		t.Errorf("RegisterParamRule(colon) = %v, want ErrInvalidRule", err)
	}

	// Override built-in rule globally & test concurrent RegisterRule + Sanitize safety
	if err := mask.RegisterRule(mask.RulePhone, func(v string) string { return "ORG-PHONE" }); err != nil {
		t.Fatalf("RegisterRule(override phone) error = %v", err)
	}
	defer mask.UnregisterRule(mask.RulePhone)
	if got := mask.Apply("+84901234567", mask.RulePhone); got != "ORG-PHONE" {
		t.Errorf("global override phone = %q, want ORG-PHONE", got)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 20 {
				_ = mask.Sanitize(record{Simple: "12345678"})
			}
		})
	}
	wg.Go(func() {
		for range 10 {
			_ = mask.RegisterRule("conc_tmp", func(v string) string { return "C" })
			mask.UnregisterRule("conc_tmp")
		}
	})
	wg.Wait()
}

func TestZeroValueMaskerAndEmbeddedStructs(t *testing.T) {
	t.Parallel()

	// Zero-value Masker is safe and matches default behavior.
	var zm mask.Masker
	type simple struct {
		Phone  string `json:"phone" mask:"phone"`
		Secret string `json:"secret" mask:"full"`
	}
	in := simple{Phone: "+84901234567", Secret: "top"}
	if got := zm.Apply("top", "full"); got != "***" {
		t.Errorf("zero Masker.Apply(full) = %q, want ***", got)
	}
	out := zm.Sanitize(in).(map[string]any)
	if out["phone"] != "+84******567" || out["secret"] != "***" {
		t.Errorf("zero Masker.Sanitize = %#v", out)
	}
	cloned := mask.StructWith(&zm, in)
	if cloned.Phone != "+84******567" || cloned.Secret != "***" {
		t.Errorf("zero Masker StructWith = %+v", cloned)
	}
	if cp, err := zm.Clone(); err != nil || cp.Apply("top", "full") != "***" {
		t.Errorf("zero Masker.Clone() = (%v, %v)", cp, err)
	}

	// Embedded anonymous structs flatten like encoding/json (outer shadows inner,
	// explicit json tags stay nested, nil embedded pointers & cycles are safe,
	// embedded time.Time with no exported fields is not flattened).
	type baseIdentity struct {
		Name     string `json:"name"`
		Phone    string `json:"phone" mask:"phone"`
		Password string `json:"password" mask:"omit"`
	}
	type ExplicitEmbed struct {
		Email string `json:"email" mask:"email"`
	}
	type ExportedEmbed struct {
		IBAN string `json:"iban" mask:"iban"`
	}
	type ptrEmbed struct {
		Card string `json:"card" mask:"card"`
	}
	type cycEmbed struct {
		*cycEmbed
		Tag string `json:"tag" mask:"full"`
	}
	type EmbeddedCode string
	type adminUser struct {
		baseIdentity
		ExportedEmbed
		*ptrEmbed
		ExplicitEmbed `json:"contact"`
		EmbeddedCode
		time.Time
		Name string `json:"name"` // shadows baseIdentity.Name
		Role string `json:"role"`
	}

	now := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	exported := ExportedEmbed{IBAN: "GB29NWBK60161331926819"}
	explicit := ExplicitEmbed{Email: "admin@example.com"}
	admin := adminUser{
		baseIdentity:  baseIdentity{Name: "inner-name", Phone: "+84901234567", Password: "pw"},
		ExportedEmbed: exported,
		ptrEmbed:      &ptrEmbed{Card: "4111-1111-1111-1234"},
		ExplicitEmbed: explicit,
		EmbeddedCode:  "A1",
		Time:          now,
		Name:          "outer-name",
		Role:          "superadmin",
	}

	am := mask.Sanitize(admin).(map[string]any)
	if am["name"] != "outer-name" ||
		am["phone"] != "+84******567" ||
		am["iban"] != "GB29**************6819" ||
		am["card"] != "4111-11**-****-1234" ||
		am["role"] != "superadmin" ||
		am["Time"] != now {
		t.Errorf("flattened admin = %#v", am)
	}
	if _, exists := am["password"]; exists {
		t.Error("embedded omitted password must not appear")
	}
	if _, exists := am["baseIdentity"]; exists {
		t.Error("anonymous embedded struct should be flattened, not nested under baseIdentity")
	}
	if am["contact"].(map[string]any)["email"] != "a***@example.com" {
		t.Errorf("explicitly tagged embed contact = %#v", am["contact"])
	}

	// Struct() also clones & masks unexported and exported embedded structs without mutating original.
	clonedAdmin := mask.Struct(admin)
	if clonedAdmin.Phone != "+84******567" || clonedAdmin.Password != "" || clonedAdmin.IBAN != "GB29**************6819" {
		t.Errorf("Struct(admin) = %+v", clonedAdmin)
	}
	if admin.Phone != "+84901234567" || admin.Password != "pw" {
		t.Fatal("Struct(admin) mutated original embedded fields")
	}

	// Nil embedded pointer is omitted cleanly
	nilBase := baseIdentity{Phone: "0901234567"}
	adminNilPtr := adminUser{baseIdentity: nilBase, Name: "a"}
	amNil := mask.Sanitize(adminNilPtr).(map[string]any)
	if _, exists := amNil["card"]; exists {
		t.Error("nil embedded pointer fields should not appear")
	}

	// Cyclic embedded pointer & max-depth embedded guard do not infinite-loop
	ce := &cycEmbed{Tag: "secret"}
	ce.cycEmbed = ce
	cm := mask.Sanitize(ce).(map[string]any)
	if cm["tag"] != "***" {
		t.Errorf("cyclic embedded struct = %#v", cm)
	}
	shallow, _ := mask.New(mask.WithMaxDepth(1))
	_ = shallow.Sanitize(admin)
}

func TestTaggedContainersAndFailClosedStructs(t *testing.T) {
	t.Parallel()

	type taggedContact struct {
		Email  string
		Secret string
	}
	type payload struct {
		Emails        []string          `json:"emails" mask:"email"`
		NilEmails     []string          `json:"nil_emails" mask:"email"`
		Pair          [2]string         `json:"pair" mask:"email"`
		Contacts      map[string]string `json:"contacts" mask:"email"`
		NilContacts   map[string]string `json:"nil_contacts" mask:"email"`
		RawToken      []byte            `json:"raw_token" mask:"token"`
		NilRawToken   []byte            `json:"nil_raw_token" mask:"token"`
		RawSecret     []byte            `json:"raw_secret" mask:"full"`
		KeyArray      [4]byte           `json:"key_array" mask:"token"`
		ContactObj    taggedContact     `json:"contact_obj" mask:"email"`
		AnySlice      any               `json:"any_slice" mask:"email"`
		AnyStruct     any               `json:"any_struct" mask:"email"`
		BadSliceIface fmt.Stringer      `json:"bad_slice_iface" mask:"email"`
		Nested        [][]string        `json:"nested" mask:"email"`
	}

	sliceIface := ptrSliceStringer{"alice@a.com", "bob@b.com"}
	in := payload{
		Emails:        []string{"alice@a.com", "bob@b.com"},
		Pair:          [2]string{"carol@c.com", "dave@d.com"},
		Contacts:      map[string]string{"primary": "eve@e.com"},
		RawToken:      []byte("sk_live_51NxYzAbCdEf1234"),
		RawSecret:     []byte("top-secret"),
		KeyArray:      [4]byte{1, 2, 3, 4},
		ContactObj:    taggedContact{Email: "alice@a.com", Secret: "leak-me-not"},
		AnySlice:      []string{"frank@f.com", "grace@g.com"},
		AnyStruct:     taggedContact{Email: "heidi@h.com", Secret: "also-secret"},
		BadSliceIface: &sliceIface,
		Nested:        [][]string{{"ivan@i.com"}},
	}

	// Sanitize masks every element of tagged slices/arrays/maps and fails closed on tagged structs.
	san := mask.Sanitize(in).(map[string]any)
	if !reflect.DeepEqual(san["emails"], []any{"a***@a.com", "b***@b.com"}) {
		t.Errorf("Sanitize emails = %#v", san["emails"])
	}
	if san["nil_emails"] != nil || san["nil_contacts"] != nil || san["nil_raw_token"] != nil {
		t.Errorf("Sanitize nil containers = (%v, %v, %v)", san["nil_emails"], san["nil_contacts"], san["nil_raw_token"])
	}
	if !reflect.DeepEqual(san["pair"], []any{"c***@c.com", "d***@d.com"}) {
		t.Errorf("Sanitize pair = %#v", san["pair"])
	}
	if !reflect.DeepEqual(san["contacts"], map[string]any{"primary": "e***@e.com"}) {
		t.Errorf("Sanitize contacts = %#v", san["contacts"])
	}
	if san["raw_token"] != "sk_l***1234" || san["raw_secret"] != "***" || san["key_array"] != "***" {
		t.Errorf("Sanitize bytes = (%v, %v, %v)", san["raw_token"], san["raw_secret"], san["key_array"])
	}
	if san["contact_obj"] != "***" || san["any_struct"] != "***" {
		t.Errorf("Sanitize tagged structs must fail closed: (%v, %v)", san["contact_obj"], san["any_struct"])
	}
	if !reflect.DeepEqual(san["any_slice"], []any{"f***@f.com", "g***@g.com"}) {
		t.Errorf("Sanitize any_slice = %#v", san["any_slice"])
	}

	// Struct clones and masks elements in-type without mutating original slices/maps.
	cp := mask.Struct(in)
	if in.Emails[0] != "alice@a.com" || in.Contacts["primary"] != "eve@e.com" || string(in.RawToken) != "sk_live_51NxYzAbCdEf1234" {
		t.Fatal("Struct mutated original tagged containers")
	}
	if !reflect.DeepEqual(cp.Emails, []string{"a***@a.com", "b***@b.com"}) || cp.NilEmails != nil {
		t.Errorf("Struct emails = %#v (nil=%v)", cp.Emails, cp.NilEmails)
	}
	if cp.Pair != [2]string{"c***@c.com", "d***@d.com"} {
		t.Errorf("Struct pair = %#v", cp.Pair)
	}
	if !reflect.DeepEqual(cp.Contacts, map[string]string{"primary": "e***@e.com"}) || cp.NilContacts != nil {
		t.Errorf("Struct contacts = %#v (nil=%v)", cp.Contacts, cp.NilContacts)
	}
	if string(cp.RawToken) != "sk_l***1234" || cp.NilRawToken != nil || string(cp.RawSecret) != "***" || cp.KeyArray != ([4]byte{}) {
		t.Errorf("Struct bytes = (%q, %v, %q, %v)", cp.RawToken, cp.NilRawToken, cp.RawSecret, cp.KeyArray)
	}
	if cp.ContactObj != (taggedContact{}) || cp.AnyStruct != "***" || cp.BadSliceIface != nil {
		t.Errorf("Struct fail-closed fields = (%+v, %#v, %#v)", cp.ContactObj, cp.AnyStruct, cp.BadSliceIface)
	}
	if !reflect.DeepEqual(cp.AnySlice, []string{"f***@f.com", "g***@g.com"}) {
		t.Errorf("Struct any_slice = %#v", cp.AnySlice)
	}

	// Depth guard on nested tagged slices fails closed in both Sanitize and Struct.
	depth1, _ := mask.New(mask.WithMaxDepth(1))
	sanDepth := depth1.Sanitize(in).(map[string]any)
	if !reflect.DeepEqual(sanDepth["nested"], []any{"***"}) {
		t.Errorf("depth1 Sanitize nested = %#v, want [***]", sanDepth["nested"])
	}
	cpDepth := mask.StructWith(depth1, in)
	if len(cpDepth.Nested) != 1 || cpDepth.Nested[0] != nil {
		t.Errorf("depth1 Struct nested = %#v, want [nil]", cpDepth.Nested)
	}

	// http.Header-like map[string][]string with WithKeyRules works in both Sanitize and StructWith.
	hdrMasker, err := mask.New(mask.WithKeyRules(map[string]string{
		"Authorization": mask.RuleToken,
		"X-Api-Key":     mask.RuleFull,
		"Cookie":        mask.RuleOmit,
	}))
	if err != nil {
		t.Fatalf("New(WithKeyRules) error = %v", err)
	}
	headers := map[string][]string{
		"Authorization": {"Bearer eyJhbGciOiJIUzI1NiJ9.sig99"},
		"X-Api-Key":     {"secret-key-1", "secret-key-2"},
		"Cookie":        {"sid=top-secret"},
		"Accept":        {"application/json"},
	}
	sanHdr := hdrMasker.Sanitize(headers).(map[string]any)
	if _, exists := sanHdr["Cookie"]; exists {
		t.Error("Sanitize should omit Cookie header")
	}
	if !reflect.DeepEqual(sanHdr["Authorization"], []any{"Bearer eyJh***ig99"}) ||
		!reflect.DeepEqual(sanHdr["X-Api-Key"], []any{"***", "***"}) {
		t.Errorf("Sanitize headers = %#v", sanHdr)
	}
	cpHdr := mask.StructWith(hdrMasker, headers)
	if headers["Authorization"][0] != "Bearer eyJhbGciOiJIUzI1NiJ9.sig99" {
		t.Fatal("StructWith mutated original headers map slice")
	}
	if _, exists := cpHdr["Cookie"]; exists {
		t.Error("StructWith should omit Cookie header")
	}
	if !reflect.DeepEqual(cpHdr["Authorization"], []string{"Bearer eyJh***ig99"}) ||
		!reflect.DeepEqual(cpHdr["X-Api-Key"], []string{"***", "***"}) ||
		!reflect.DeepEqual(cpHdr["Accept"], []string{"application/json"}) {
		t.Errorf("StructWith headers = %#v", cpHdr)
	}
}

func FuzzMaskers(f *testing.F) {
	for _, seed := range []string{
		"",
		"a",
		"1234",
		"+84901234567",
		"alice@example.com",
		"1600 Amphitheater Pkwy, Mountain View, CA 94105",
		"123 Lê Lợi, Q. 1, TP. Hồ Chí Minh",
		"1995-08-24",
		"24/08/1995",
		"4111-1111-1111-1234",
		"DE89 3704 0044 0532 0130 00",
		"123-45-6789",
		"079201012345",
		"Nguyễn Văn An",
		"192.168.1.42:8080",
		"[2001:db8::1]:443",
		"00:1A:2B:3C:4D:5E",
		"001a.2b3c.4d5e",
		"postgres://user:pass@db:5432/app?token=abc#frag",
		"Bearer eyJhbGciOiJIUzI1NiJ9.payload.1234",
		"😀😁😂🤣😃😄😅😆😉😊",
		"\xff\xfe\xfd",
	} {
		f.Add(seed)
	}

	maskers := []func(string) string{
		mask.Phone,
		mask.Email,
		mask.Address,
		mask.DOB,
		mask.Card,
		mask.IBAN,
		mask.SSN,
		mask.ID,
		mask.Name,
		mask.IP,
		mask.MAC,
		mask.URL,
		mask.Token,
		mask.First4,
		mask.Last4,
		mask.Hash,
	}

	f.Fuzz(func(t *testing.T, input string) {
		validIn := utf8.ValidString(input)
		for _, fn := range maskers {
			out := fn(input)
			if out == "" {
				t.Errorf("masker returned empty string for input %q", input)
			}
			if validIn && !utf8.ValidString(out) {
				t.Errorf("masker broke UTF-8 validity: in=%q out=%q", input, out)
			}
		}
		if out := mask.Keep(input, 2, 3); out == "" || (validIn && !utf8.ValidString(out)) {
			t.Errorf("Keep(%q) = %q", input, out)
		}
		if out := mask.HMAC(input, "salt"); !strings.HasPrefix(out, "hmac:") {
			t.Errorf("HMAC(%q) = %q", input, out)
		}
	})
}
