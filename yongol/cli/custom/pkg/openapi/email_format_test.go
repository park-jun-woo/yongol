//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what emailFormat — 이름이 email로 끝나는 요청 본문 문자열에 format: email이 없으면 OAL-002, 중첩·배열 안도 본다, emailVerified 같은 이름은 아님
package openapi

import (
	"slices"
	"testing"
)

func TestEmailFormat(t *testing.T) {
	for schema, want := range map[string][]string{
		"              type: object\n              properties:\n                contactEmail: {type: string}\n": {"13:17 OAL-002"},
		"              type: object\n              properties:\n                invites:\n                  type: array\n                  items:\n                    type: object\n                    properties:\n                      email: {type: string}\n": {"18:23 OAL-002"},
		"              type: object\n              properties:\n                email: {type: string, format: email}\n": {},
		"              type: object\n              properties:\n                emailVerified: {type: string}\n": {},
	} {
		if got := codeLines(bodyDoc(schema), CodeEmailFormat); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v\n%s", got, want, schema)
		}
	}
}
