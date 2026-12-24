//ff:func feature=manifest type=test control=sequence
//ff:what Resolve — CSRF 블록이 있고 enabled가 없으면 켜짐(레거시는 꺼짐이었다, 회귀)
package manifest

import "testing"

func TestResolveCSRF(t *testing.T) {
	csrf := func(c *CSRF) bool { return Resolve(&Manifest{Backend: Backend{Auth: &Auth{CSRF: c}}}).CSRF }
	if !csrf(nil) {
		t.Error("no csrf block: on")
	}
	if !csrf(&CSRF{}) {
		t.Error("REGRESSION: csrf block without enabled must be ON (the legacy parser turned it off)")
	}
	if !csrf(&CSRF{Enabled: ptrBool(true)}) {
		t.Error("enabled true: on")
	}
	if csrf(&CSRF{Enabled: ptrBool(false)}) {
		t.Error("enabled false: off")
	}
}
