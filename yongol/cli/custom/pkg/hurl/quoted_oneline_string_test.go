//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what quotedOnelineString — "..." 안의 글을 이스케이프 없이 그대로. 여는 " 없음, 줄바꿈·끝 앞에서 닫는 " 없음은 회복 불가
package hurl

import "testing"

func TestQuotedOnelineString(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"\"/a b\"x", "/a b", "", 6},
		{"\"a\\\"", "a\\", "", 4},
		{"\"\"", "", "", 2},
		{"x", "", "1:1 fatal Parsing literal: expecting '\"'", 1},
		{"\"ab\ncd\"", "", "1:4 fatal Parsing literal: expecting '\"'", 4},
		{"\"ab", "", "1:4 fatal Parsing literal: expecting '\"'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := quotedOnelineString(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("quotedOnelineString(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
