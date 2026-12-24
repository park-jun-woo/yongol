//ff:func feature=style type=test control=sequence
//ff:what unitName — 빈 단위는 "no unit", 나머지는 단위 그대로
package style

import "testing"

func TestUnitName(t *testing.T) {
	if got := unitName(""); got != "no unit" {
		t.Errorf(`unitName("") = %q, want "no unit"`, got)
	}
	if got := unitName("rem"); got != "rem" {
		t.Errorf(`unitName("rem") = %q, want "rem"`, got)
	}
}
