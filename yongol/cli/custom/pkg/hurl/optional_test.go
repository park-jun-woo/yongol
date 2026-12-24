//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what optional — 성공은 ok=true, 회복 가능 실패는 커서를 되돌리고 ok=false, 회복 불가 실패는 오류(커서 그대로)
package hurl

import "testing"

func TestOptional(t *testing.T) {
	lit := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return s, literal(r, s) }
	}
	rec := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return recoverable(r, lit(s)) }
	}
	cases := []struct {
		name string
		in   string
		f    parseFn[string]
		want string
		ok   bool
		err  string
		idx  int
	}{
		{"present", "ab", lit("ab"), "ab", true, "", 2},
		{"present recoverable", "abc", rec("ab"), "ab", true, "", 2},
		{"absent", "ab", rec("ax"), "", false, "", 0},
		{"absent at end", "", rec("a"), "", false, "", 0},
		{"fatal", "ab", lit("ax"), "", false, "1:1 fatal Parsing literal: expecting 'ax'", 2},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, ok, err := optional(r, c.f)
		if got != c.want || ok != c.ok || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("%s: optional = %q, %v, %q, idx %d; want %q, %v, %q, idx %d", c.name, got, ok, describeError(err), r.idx, c.want, c.ok, c.err, c.idx)
		}
	}
}
