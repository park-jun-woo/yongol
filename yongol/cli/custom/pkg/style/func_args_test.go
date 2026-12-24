//ff:func feature=style type=test control=iteration dimension=1
//ff:what funcArgs — 공백·쉼표·빗금 알파 꼴에서 세 채널과 불투명 여부를 꺼내고 채널 수나 알파가 틀리면 거부한다
package style

import (
	"fmt"
	"testing"
)

func TestFuncArgs(t *testing.T) {
	cases := []struct {
		in     string
		args   string
		opaque bool
		ok     bool
	}{
		{"rgb(1 2 3)", "[1 2 3]", true, true},
		{"rgb(1, 2, 3)", "[1 2 3]", true, true},
		{"rgba(1, 2, 3, 0.5)", "[1 2 3]", false, true},
		{"rgb(1 2 3 / 50%)", "[1 2 3]", false, true},
		{"rgb(1 2 3 / 100%)", "[1 2 3]", true, true},
		{"rgb(1 2 3 / 1)", "[1 2 3]", true, true},
		{"rgb(1 2 3 / x)", "[1 2 3]", false, false},
		{"rgb(1 2)", "[]", false, false},
		{"rgb(1 2 3 4 5)", "[]", false, false},
	}
	for _, tc := range cases {
		args, opaque, ok := funcArgs(tc.in)
		if got := fmt.Sprint(args); got != tc.args || opaque != tc.opaque || ok != tc.ok {
			t.Errorf("funcArgs(%q) = %s, %v, %v; want %s, %v, %v", tc.in, got, opaque, ok, tc.args, tc.opaque, tc.ok)
		}
	}
}
