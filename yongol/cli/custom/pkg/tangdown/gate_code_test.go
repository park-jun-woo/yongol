//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what gateCode — 전이는 409, 그 밖의 종류는 ""
package tangdown

import "testing"

func TestGateCode(t *testing.T) {
	cases := map[CaseKind]string{CaseTransition: "409", "": ""}
	for kind, want := range cases {
		if got := gateCode(kind); got != want {
			t.Errorf("gateCode(%q) = %q, want %q", kind, got, want)
		}
	}
}
