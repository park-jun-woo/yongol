//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what withRecoverable — 회복 가능 여부만 바꾼 새 사본(원본은 그대로, 위치·종류·인자는 같다)
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestWithRecoverable(t *testing.T) {
	pos := diagnostic.Pos{File: "t.hurl", Line: 3, Col: 7}
	cases := []struct {
		in  parseError
		rec bool
	}{
		{parseError{pos: pos, recoverable: false, kind: errMethod, arg: "get"}, true},
		{parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "]"}, false},
		{parseError{pos: pos, recoverable: true, kind: errSpace}, true},
		{parseError{pos: pos, recoverable: false, kind: errStatus}, false},
	}
	for _, c := range cases {
		orig := c.in
		got := withRecoverable(&c.in, c.rec)
		want := orig
		want.recoverable = c.rec
		if got == &c.in || *got != want || c.in != orig {
			t.Errorf("withRecoverable(%+v, %v) = %+v (same pointer %v), original now %+v", orig, c.rec, *got, got == &c.in, c.in)
		}
	}
}
