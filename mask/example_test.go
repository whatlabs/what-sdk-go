// Copyright (c) 2026 WhatLabs

package mask_test

import (
	"fmt"

	"github.com/whatlabs/what-sdk-go/mask"
)

func ExamplePhone() {
	fmt.Println(mask.Phone("+84901234567"))
	fmt.Println(mask.Phone("0901234567"))
	// Output:
	// +84******567
	// 090****567
}

func ExampleEmail() {
	fmt.Println(mask.Email("alice@example.com"))
	// Output:
	// a***@example.com
}

func ExampleCard() {
	fmt.Println(mask.Card("4111-1111-1111-1234"))
	// Output:
	// 4111-11**-****-1234
}

func ExampleAddress() {
	fmt.Println(mask.Address("123 Lê Lợi, P. Bến Nghé, Q. 1, TP. Hồ Chí Minh"))
	fmt.Println(mask.Address("1600 Amphitheater Pkwy, Mountain View, CA 94105"))
	// Output:
	// ***, TP. Hồ Chí Minh
	// ***, CA 941**
}

func ExampleIBAN() {
	fmt.Println(mask.IBAN("DE89 3704 0044 0532 0130 00"))
	fmt.Println(mask.SSN("123-45-6789"))
	fmt.Println(mask.DOB("1995-08-24"))
	fmt.Println(mask.MAC("00:1A:2B:3C:4D:5E"))
	// Output:
	// DE89 **** **** **** **30 00
	// ***-**-6789
	// 1995-**-**
	// 00:1A:2B:**:**:**
}

func ExampleStruct() {
	type User struct {
		FullName string `json:"full_name" mask:"name"`
		Password string `json:"password,omitempty" mask:"omit"`
		Phone    string `json:"phone" mask:"phone"`
		Email    string `json:"email" mask:"email"`
	}

	user := User{
		FullName: "Nguyễn Văn An",
		Password: "super-secret",
		Phone:    "+84901234567",
		Email:    "an@example.com",
	}

	safe := mask.Struct(user)
	fmt.Printf("name=%q phone=%q email=%q password=%q\n",
		safe.FullName, safe.Phone, safe.Email, safe.Password)
	// Output:
	// name="N*** V*** A***" phone="+84******567" email="a***@example.com" password=""
}

func ExampleSanitize() {
	type AuditPayload struct {
		Username string `json:"username"`
		Password string `json:"password" mask:"omit"`
		ClientIP string `json:"client_ip" mask:"ip"`
	}

	out := mask.Sanitize(AuditPayload{
		Username: "alice",
		Password: "secret",
		ClientIP: "192.168.1.42",
	}).(map[string]any)

	_, hasPassword := out["password"]
	fmt.Printf("user=%s ip=%s has_password=%v\n", out["username"], out["client_ip"], hasPassword)
	// Output:
	// user=alice ip=192.168.*.* has_password=false
}

func ExampleEncrypt() {
	const key = "0123456789abcdef" // AES-128

	ciphertext, err := mask.Encrypt("secret-token", key)
	if err != nil {
		panic(err)
	}
	plain, err := mask.Decrypt(ciphertext, key)
	if err != nil {
		panic(err)
	}
	fmt.Println(plain)
	// Output:
	// secret-token
}

func ExampleRegisterRule() {
	_ = mask.RegisterRule("pii", func(v string) string {
		return "PII:" + mask.Last4(v)
	})
	defer mask.UnregisterRule("pii")

	type Account struct {
		Code string `mask:"pii"`
	}
	safe := mask.Struct(Account{Code: "ACCT123456"})
	fmt.Println(safe.Code)
	// Output:
	// PII:******3456
}

func ExampleWithKeyRules() {
	m, err := mask.New(mask.WithKeyRules(map[string]string{
		"password":      mask.RuleOmit,
		"authorization": mask.RuleToken,
	}))
	if err != nil {
		panic(err)
	}

	headers := map[string]string{
		"Password":      "secret",
		"Authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.1234",
		"X-Trace-Id":    "tr-42",
	}
	safe := mask.StructWith(m, headers)
	_, hasPassword := safe["Password"]
	fmt.Printf("auth=%s trace=%s has_password=%v\n", safe["Authorization"], safe["X-Trace-Id"], hasPassword)
	// Output:
	// auth=Bearer eyJh***1234 trace=tr-42 has_password=false
}
