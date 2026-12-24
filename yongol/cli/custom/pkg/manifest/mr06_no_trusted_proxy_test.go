//ff:func feature=manifest type=test control=sequence
//ff:what mr06NoTrustedProxy — 항목이 있으면 발견 하나(이름 나열), 없으면 없음
package manifest

import (
	"strings"
	"testing"
)

func TestMr06NoTrustedProxy(t *testing.T) {
	expectFindings(t, mr06NoTrustedProxy(testInput(t, "backend:\n  module: m\n")))
	got := mr06NoTrustedProxy(testInput(t, "backend:\n  rate_limit:\n    Signup: {rate: 5, period: 1m}\n    Login: {rate: 5, period: 1m}\n"))
	expectFindings(t, got, "backend.rate_limit")
	if !strings.Contains(got[0].Message, "Login, Signup") {
		t.Errorf("message lacks names: %s", got[0].Message)
	}
}
