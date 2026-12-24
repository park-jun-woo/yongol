//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what predicateKeyword — 술어 철자와 값 앞 공백(연산자 0개 이상, 단어 1개 이상), 철자 없음은 회복 가능, 공백 없음은 회복 불가
package hurl

import "testing"

func TestPredicateKeyword(t *testing.T) {
	equals := predicateSpec{op: "==", word: "equals", hasValue: true}
	contains := predicateSpec{op: "contains", hasValue: true}
	exists := predicateSpec{op: "exists"}
	cases := []struct {
		spec predicateSpec
		in   string
		want string
		idx  int
	}{
		{exists, "exists", "", 6},
		{exists, "existsX", "", 6},
		{exists, "isEmpty", "1:1 recoverable Parsing literal: expecting 'exists'", 0},
		{contains, "contains \t\"a\"", "", 10},
		{contains, "contains\"a\"", "1:9 fatal Parsing space: expecting a space", 8},
		{contains, "contain", "1:1 recoverable Parsing literal: expecting 'contains'", 0},
		{equals, "==1", "", 2},
		{equals, "==  1", "", 4},
		{equals, "equals 1", "", 7},
		{equals, "equals1", "1:7 fatal Parsing space: expecting a space", 6},
		{equals, "!= 1", "1:1 recoverable Parsing literal: expecting '<equals> or <==>'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		if got := describeError(predicateKeyword(r, c.spec)); got != c.want || r.idx != c.idx {
			t.Errorf("predicateKeyword(%q, %q) = %q (idx %d), want %q (idx %d)", c.spec.op, c.in, got, r.idx, c.want, c.idx)
		}
	}
}
