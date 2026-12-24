//ff:func feature=style type=test control=iteration dimension=1
//ff:what before — 줄이 앞서거나 같은 줄에서 열이 앞설 때만 참인가
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestBefore(t *testing.T) {
	pos := func(line, col int) diagnostic.Pos { return diagnostic.Pos{File: "style.css", Line: line, Col: col} }
	cases := []struct {
		a, b diagnostic.Pos
		want bool
	}{
		{pos(1, 9), pos(2, 1), true},
		{pos(2, 1), pos(1, 9), false},
		{pos(3, 2), pos(3, 5), true},
		{pos(3, 5), pos(3, 2), false},
		{pos(3, 5), pos(3, 5), false},
	}
	for _, tc := range cases {
		if got := before(tc.a, tc.b); got != tc.want {
			t.Errorf("before(%d:%d, %d:%d) = %v, want %v", tc.a.Line, tc.a.Col, tc.b.Line, tc.b.Col, got, tc.want)
		}
	}
}
