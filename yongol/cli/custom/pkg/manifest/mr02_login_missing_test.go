//ff:func feature=manifest type=test control=sequence
//ff:what mr02LoginMissing — Login 키가 없으면(비어 있어도) 걸린다
package manifest

import "testing"

func TestMr02LoginMissing(t *testing.T) {
	expectFindings(t, mr02LoginMissing(testInput(t, "backend:\n  module: m\n")), "backend.rate_limit")
	expectFindings(t, mr02LoginMissing(testInput(t, "backend:\n  rate_limit:\n    Signup: {rate: 5, period: 1m}\n")), "backend.rate_limit")
	expectFindings(t, mr02LoginMissing(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n")))
}
