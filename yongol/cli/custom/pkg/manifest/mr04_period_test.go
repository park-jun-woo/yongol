//ff:func feature=manifest type=test control=sequence
//ff:what mr04Period — period가 양수 duration이 아니면(빈 값, 7d 포함) 걸린다
package manifest

import "testing"

func TestMr04Period(t *testing.T) {
	expectFindings(t, mr04Period(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n")))
	expectFindings(t, mr04Period(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5}\n    Signup: {rate: 5, period: 7d}\n")), "backend.rate_limit.Login.period", "backend.rate_limit.Signup.period")
}
