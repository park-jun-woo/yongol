//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keyColon — 키·공백·":"·공백(자리표시자 키 포함), 키나 ":"가 없으면 회복 가능
package hurl

import (
	"fmt"
	"testing"
)

func TestKeyColon(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"Host: x", "Host@1:1", "", 6},
		{"{{k}}-id \t:\tx", "{{k}}-id@1:1", "", 12},
		{"", "@0:0", "1:1 recoverable Parsing literal: expecting 'key-string'", 0},
		{"[Asserts]", "@0:0", "1:1 recoverable Parsing literal: expecting 'key-string'", 9},
		{"Host x", "@0:0", "1:6 recoverable Parsing literal: expecting ':'", 6},
		{"Host", "@0:0", "1:5 recoverable Parsing literal: expecting ':'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		key, err := keyColon(r)
		got := fmt.Sprintf("%s@%d:%d", key.String(), key.Line, key.Col)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("keyColon(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
