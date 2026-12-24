//ff:func feature=manifest type=test control=sequence
//ff:what msCSRFDisabled — csrf.enabled: false 명시만 참(auth·csrf·enabled 없음, true는 거짓)
package manifest

import (
	"testing"
)

func TestMsCSRFDisabled(t *testing.T) {
	of := func(a *Auth) bool {
		in := &input{m: &Manifest{Backend: Backend{Auth: a}}}
		cookie, bearer := ms01CSRFOffCookie(in), ms02CSRFOffBearer(in)
		if len(cookie) != len(bearer) {
			t.Errorf("CSRF observations differ for %v", a)
		}
		return len(cookie) > 0
	}
	on, off := true, false
	if of(nil) || of(&Auth{}) || of(&Auth{CSRF: &CSRF{}}) || of(&Auth{CSRF: &CSRF{Enabled: &on}}) {
		t.Error("not explicitly disabled: want false")
	}
	if !of(&Auth{CSRF: &CSRF{Enabled: &off}}) {
		t.Error("enabled: false: want true")
	}
}
