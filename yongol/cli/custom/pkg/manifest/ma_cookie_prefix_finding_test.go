//ff:func feature=manifest type=test control=sequence
//ff:what maCookiePrefixFinding — 빈 이름·__Host-·__Secure-는 통과, 접두사 없는 이름은 걸린다
package manifest

import "testing"

func TestMaCookiePrefixFinding(t *testing.T) {
	expectFindings(t, maCookiePrefixFinding("p", ""))
	expectFindings(t, maCookiePrefixFinding("p", "__Host-sid"))
	expectFindings(t, maCookiePrefixFinding("p", "__Secure-sid"))
	expectFindings(t, maCookiePrefixFinding("p", "sid"), "p")
}
