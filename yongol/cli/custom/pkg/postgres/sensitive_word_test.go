//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sensitiveWord — 민감한 낱말을 "_" 낱말 단위로(대소문자 무시, 복수 s 허용)찾고, 낱말 가운데 끼인 글자(shipping의 pin)는 놓아 두는지
package postgres

import "testing"

func TestSensitiveWord(t *testing.T) {
	cases := map[string]string{
		"password_hash":  "password",
		"Access_Token":   "token",
		"refresh_tokens": "token",
		"pin_code":       "pin",
		"user_ssn":       "ssn",
		"private_key":    "private_key",
		"card_number":    "card_number",
		"shipping":       "",
		"opinion":        "",
		"hashtag":        "",
		"private_note":   "",
		"key":            "",
		"email":          "",
	}
	for name, want := range cases {
		if got := sensitiveWord(name); got != want {
			t.Errorf("sensitiveWord(%q) = %q, want %q", name, got, want)
		}
	}
}
