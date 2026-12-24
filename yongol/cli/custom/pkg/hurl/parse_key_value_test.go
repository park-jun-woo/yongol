//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keyValue — "키: 값" 한 줄(앞 빈 줄·주석 건너뜀, 뒤 공백·주석 제외), 키·":" 없으면 회복 가능, 값·줄 끝 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestKeyValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"Host: example.com\n", "1:1 Host@1:1=example.com@1:7", "", 18},
		{"\n# c\n  X-A : b c  # note\nnext", "3:3 X-A@3:3=b c@3:9", "", 25},
		{"a:", "1:1 a@1:1=@1:3", "", 2},
		{": x", "0:0 @0:0=@0:0", "1:1 recoverable Parsing literal: expecting 'key-string'", 0},
		{"Host example.com", "0:0 @0:0=@0:0", "1:6 recoverable Parsing literal: expecting ':'", 6},
		{`a: \q`, "0:0 @0:0=@0:0", "1:5 fatal Parsing escape character: the escaping sequence is not valid", 5},
		{"a: b\tc", "0:0 @0:0=@0:0", "1:6 fatal Parsing literal: expecting 'line_terminator'", 6},
	}
	for _, c := range cases {
		r := testReader(c.in)
		kv, err := parseKeyValue(r)
		got := fmt.Sprintf("%d:%d %s@%d:%d=%s@%d:%d", kv.Line, kv.Col, kv.Key.String(), kv.Key.Line, kv.Key.Col, kv.Value.String(), kv.Value.Line, kv.Value.Col)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("keyValue(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
