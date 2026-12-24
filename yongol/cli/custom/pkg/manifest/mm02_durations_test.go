//ff:func feature=manifest type=test control=sequence
//ff:what mm02Durations — 선언된 pending_ttl·setup_ttl·lockout이 양수 duration이 아니면 걸린다
package manifest

import "testing"

func TestMm02Durations(t *testing.T) {
	expectFindings(t, mm02Durations(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm02Durations(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      pending_ttl: 5m\n")))
	expectFindings(t, mm02Durations(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      pending_ttl: \"5\"\n      setup_ttl: 1d\n      lockout: 0s\n")), "backend.auth.mfa.pending_ttl", "backend.auth.mfa.setup_ttl", "backend.auth.mfa.lockout")
}
