//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what duration — 정수와 선택 단위(ms s m), 숫자 없음은 회복 가능, 다른 단위는 그 자리에서 회복 불가
package hurl

import "testing"

func TestDuration(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"3", `1:1 duration "3"`, "", 1},
		{"500ms", `1:1 duration "500ms"`, "", 5},
		{"2s\n", `1:1 duration "2s"`, "", 2},
		{"1m", `1:1 duration "1m"`, "", 2},
		{"10 ms", `1:1 duration "10"`, "", 2},
		{"5h", `0:0  ""`, "1:2 fatal Parsing duration: the duration unit is not valid. Did you mean s?", 2},
		{"10mss", `0:0  ""`, "1:3 fatal Parsing duration: the duration unit is not valid. Did you mean ms?", 5},
		{"x", `0:0  ""`, "1:1 recoverable Parsing literal: expecting 'natural'", 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := duration(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("duration(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
