//ff:func feature=ftpg type=test control=iteration dimension=1
//ff:what stringDefault — 문자열 리터럴(겹친 따옴표, ::형 변환)만 값으로, 나머지는 거짓
package ftpg

import "testing"

func TestStringDefault(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"'draft'", "draft", true},
		{" 'it''s'::text ", "it's", true},
		{"'a'::character varying", "a", true},
		{"''", "", true},
		{"now()", "", false},
		{"0", "", false},
		{"'a' || 'b'", "a", false},
		{"'a'::text || 'b'", "a", false},
		{"'open", "", false},
	}
	for _, c := range cases {
		if got, ok := stringDefault(c.in); ok != c.ok || (ok && got != c.want) {
			t.Errorf("%q: got %q %v, want %q %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
