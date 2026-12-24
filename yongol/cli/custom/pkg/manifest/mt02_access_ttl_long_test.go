//ff:func feature=manifest type=test control=sequence
//ff:what mt02AccessTTLLong — access 수명이 30분을 넘으면 걸린다
package manifest

import "testing"

func TestMt02AccessTTLLong(t *testing.T) {
	expectFindings(t, mt02AccessTTLLong(testInput(t, "backend:\n  auth:\n    access_token_ttl: 30m\n")))
	expectFindings(t, mt02AccessTTLLong(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, mt02AccessTTLLong(testInput(t, "backend:\n  auth:\n    access_token_ttl: 1h\n")), "backend.auth.access_token_ttl")
	expectFindings(t, mt02AccessTTLLong(testInput(t, "backend:\n  auth:\n    access_token_ttl: 7d\n")))
	expectFindings(t, mt02AccessTTLLong(testInput(t, "kind: Project\n")))
}
