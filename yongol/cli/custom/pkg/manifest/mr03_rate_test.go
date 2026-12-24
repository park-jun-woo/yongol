//ff:func feature=manifest type=test control=sequence
//ff:what mr03Rate — rate가 1 미만(nil 항목 포함)이면 걸린다
package manifest

import "testing"

func TestMr03Rate(t *testing.T) {
	expectFindings(t, mr03Rate(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n")))
	expectFindings(t, mr03Rate(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 0, period: 1m}\n    Signup: {rate: 3, period: 1m}\n")), "backend.rate_limit.Login.rate")
	expectFindings(t, mr03Rate(testInput(t, "backend:\n  rate_limit:\n    Login:\n")), "backend.rate_limit.Login.rate")
}
