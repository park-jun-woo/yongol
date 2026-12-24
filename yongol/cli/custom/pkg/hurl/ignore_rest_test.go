//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what ignoreRest — 남은 글이 없거나 공백뿐이면 진단 없음, 있으면 커서 자리에 "Hurl 6.0.0 ignores ..." 진단
package hurl

import (
	"fmt"
	"testing"
)

func TestIgnoreRest(t *testing.T) {
	cases := []struct {
		in    string
		idx   int
		where string
		want  string
	}{
		{"abc", 3, "after x", "[]"},
		{"a  \t", 1, "after x", "[]"},
		{"a b", 1, "after the cookie name", `[t.hurl:1:2: HUP-003 [check]: Hurl 6.0.0 ignores " b" after the cookie name]`},
		{"é\"q\"", 1, "after y", `[t.hurl:1:3: HUP-003 [check]: Hurl 6.0.0 ignores "\"q\"" after y]`},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.idx
		ignoreRest(r, c.where)
		if got := fmt.Sprint(*r.ignored); got != c.want || r.idx != c.idx {
			t.Errorf("ignoreRest(%q at %d) = %s, idx %d; want %s, idx %d", c.in, c.idx, got, r.idx, c.want, c.idx)
		}
	}
}
