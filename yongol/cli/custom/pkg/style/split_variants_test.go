//ff:func feature=style type=test control=iteration dimension=1
//ff:what splitVariants — 대괄호·괄호 밖 콜론에서만 나누고 마지막 조각(바탕)은 늘 있는지 본다
package style

import (
	"fmt"
	"testing"
)

func TestSplitVariants(t *testing.T) {
	cases := []struct{ in, want string }{
		{"p-4", `["p-4"]`},
		{"", `[""]`},
		{"a:b:c", `["a" "b" "c"]`},
		{":", `["" ""]`},
		{"[&:hover]:x", `["[&:hover]" "x"]`},
		{"supports-(display:grid):grid", `["supports-(display:grid)" "grid"]`},
		{"group-[.a:b]:bg-(--c):y", `["group-[.a:b]" "bg-(--c)" "y"]`},
		{"a]:b:c", `["a]" "b" "c"]`}, // a stray "]" does not take the depth below 0
	}
	for _, tc := range cases {
		if got := fmt.Sprintf("%q", splitVariants(tc.in)); got != tc.want {
			t.Errorf("splitVariants(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
