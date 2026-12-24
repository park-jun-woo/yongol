//ff:func feature=manifest type=test control=sequence
//ff:what mt01TokenTTL — 양수 Go duration이 아닌 선언 수명이 걸린다(7d, R-46 회귀)
package manifest

import "testing"

func TestMt01TokenTTL(t *testing.T) {
	expectFindings(t, mt01TokenTTL(testInput(t, "backend:\n  auth:\n    access_token_ttl: 15m\n    refresh_token_ttl: 168h\n")))
	expectFindings(t, mt01TokenTTL(testInput(t, "backend:\n  auth:\n    refresh_token_ttl: 7d\n")), "backend.auth.refresh_token_ttl")
	expectFindings(t, mt01TokenTTL(testInput(t, "backend:\n  auth:\n    access_token_ttl: 0s\n    refresh_token_ttl: abc\n")), "backend.auth.access_token_ttl", "backend.auth.refresh_token_ttl")
	expectFindings(t, mt01TokenTTL(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, mt01TokenTTL(testInput(t, "kind: Project\n")))
}
