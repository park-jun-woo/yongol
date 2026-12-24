//ff:func feature=manifest type=test control=sequence
//ff:what mr01RateLimitMissing — 비면 걸리고 항목이 있으면 안 걸린다(auth 유무 무관)
package manifest

import "testing"

func TestMr01RateLimitMissing(t *testing.T) {
	expectFindings(t, mr01RateLimitMissing(testInput(t, "backend:\n  module: m\n")), "backend.rate_limit")
	expectFindings(t, mr01RateLimitMissing(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n")))
}
