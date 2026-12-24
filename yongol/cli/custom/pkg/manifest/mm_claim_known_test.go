//ff:func feature=manifest type=test control=sequence
//ff:what mmClaimKnown — 선언된 클레임 키면 참, 아니면 거짓
package manifest

import (
	"testing"
)

func TestMmClaimKnown(t *testing.T) {
	a := &Auth{Claims: map[string]Claim{"ID": {Key: "sub"}}}
	if !mmClaimKnown(a, "sub") {
		t.Error("declared key: want true")
	}
	if mmClaimKnown(a, "ID") {
		t.Error("field name is not a key: want false")
	}
	for _, key := range []string{"", "sub", "ID", "sub,ID", "SUB"} {
		got := len(mmExplicitClaims(a, &MFA{AccountClaim: key})) == 0
		if got != (key == "" || mmClaimKnown(a, key)) {
			t.Errorf("MFV-032 changed for %q", key)
		}
	}
}
