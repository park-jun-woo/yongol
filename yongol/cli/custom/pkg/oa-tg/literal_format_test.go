//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what literalFormat — RFC 3339, YYYY-MM-DD, uuid 꼴은 읽히고 아니면 거짓, 다른 format은 모두 참
package oatg

import "testing"

func TestLiteralFormat(t *testing.T) {
	cases := []struct {
		v, f string
		want bool
	}{
		{"2026-01-02T03:04:05Z", "date-time", true},
		{"2026-01-02", "date-time", false},
		{"2026-01-02", "date", true},
		{"yesterday", "date", false},
		{"123e4567-e89b-12d3-a456-426614174000", "uuid", true},
		{"123", "uuid", false},
		{"anything", "email", true},
	}
	for _, c := range cases {
		if got := literalFormat(c.v, c.f); got != c.want {
			t.Errorf("%q %s: %v", c.v, c.f, got)
		}
	}
}
