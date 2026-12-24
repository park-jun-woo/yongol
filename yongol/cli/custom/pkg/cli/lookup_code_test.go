//ff:func feature=cli type=test control=sequence
//ff:what lookupCode — SSOT 안의 코드는 찾고, 다른 SSOT 접두사 코드는 못 찾는다
package cli

import "testing"

func TestLookupCode(t *testing.T) {
	if c, ok := lookupCode(findSSOT("hurl"), "HUP-002"); !ok || c.Code != "HUP-002" {
		t.Errorf("HUP-002: %v %v", c, ok)
	}
	if _, ok := lookupCode(findSSOT("models"), "PGP-001"); ok {
		t.Error("PGP-001 found in models")
	}
}
