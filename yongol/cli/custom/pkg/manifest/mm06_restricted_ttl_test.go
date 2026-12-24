//ff:func feature=manifest type=test control=sequence
//ff:what mm06RestrictedTTL — 선언된 pending_ttl·setup_ttl이 15분을 넘으면 걸린다(enabled: false여도)
package manifest

import "testing"

func TestMm06RestrictedTTL(t *testing.T) {
	expectFindings(t, mm06RestrictedTTL(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm06RestrictedTTL(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      pending_ttl: 15m\n      setup_ttl: bad\n")))
	expectFindings(t, mm06RestrictedTTL(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      pending_ttl: 16m\n      setup_ttl: 1h\n      enabled: false\n")), "backend.auth.mfa.pending_ttl", "backend.auth.mfa.setup_ttl")
}
