//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what choice — 첫 성공, 회복 가능 실패 후 되돌려 다음 대안, 회복 불가 실패는 즉시, 마지막 대안 실패는 그대로
package hurl

import "testing"

func TestChoice(t *testing.T) {
	lit := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return s, literal(r, s) }
	}
	rec := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return recoverable(r, lit(s)) }
	}
	cases := []struct {
		name string
		in   string
		fs   []parseFn[string]
		want string
		err  string
		idx  int
	}{
		{"first succeeds", "ab", []parseFn[string]{rec("a"), lit("ab")}, "a", "", 1},
		{"recoverable failure rewinds", "ab", []parseFn[string]{rec("ax"), lit("ab")}, "ab", "", 2},
		{"two recoverable failures", "ab", []parseFn[string]{rec("x"), rec("ax"), lit("a")}, "a", "", 1},
		{"fatal failure stops", "ab", []parseFn[string]{lit("ax"), lit("ab")}, "ax", "1:1 fatal Parsing literal: expecting 'ax'", 2},
		{"last recoverable failure kept", "ab", []parseFn[string]{rec("x"), rec("ay")}, "ay", "1:1 recoverable Parsing literal: expecting 'ay'", 2},
		{"single alternative", "ab", []parseFn[string]{lit("ab")}, "ab", "", 2},
		{"single failing alternative", "", []parseFn[string]{lit("a")}, "a", "1:1 fatal Parsing literal: expecting 'a'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := choice(r, c.fs)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("%s: choice = %q, %q, idx %d; want %q, %q, idx %d", c.name, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
