//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Conditions.holds — 조건마다 해당 필드를 읽고 모르는 조건은 거짓
package manifest

import "testing"

func TestConditionsHolds(t *testing.T) {
	all := Conditions{NoCookie: true, Cookie: true, Proxy: true, MFAOff: true, CORSOff: true, TraceOff: true, FrontOff: true, OpenCLI: true, Tongmun: true}
	for _, x := range []Cond{XNoCookie, XCookie, XProxy, XMFAOff, XCORSOff, XTraceOff, XFrontOff, XOpenCLI, XTongmun} {
		if !all.holds(x) || (Conditions{}).holds(x) {
			t.Errorf("%s: holds must follow its field", x)
		}
	}
	if all.holds("X-UNKNOWN") {
		t.Error("an unknown condition must not hold")
	}
}
