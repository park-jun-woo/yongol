//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what passwordMinLength — 이름이 password로 끝나거나 format: password인 문자열에 minLength가 없으면 property 키에 OAL-001
package openapi

import (
	"slices"
	"testing"
)

func TestPasswordMinLength(t *testing.T) {
	for schema, want := range map[string][]string{
		"              type: object\n              properties:\n                new_password: {type: string}\n":                       {"13:17 OAL-001"},
		"              type: object\n              properties:\n                secret: {type: string, format: password}\n":           {"13:17 OAL-001"},
		"              type: object\n              properties:\n                password: {type: [string, \"null\"], minLength: 8}\n": {},
		"              type: object\n              properties:\n                passwordChangedAt: {type: string, format: date-time}\n": {},
		"              type: object\n              properties:\n                hasPassword: {type: boolean}\n":                       {},
	} {
		if got := codeLines(bodyDoc(schema), CodePasswordMinLength); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v\n%s", got, want, schema)
		}
	}
}
