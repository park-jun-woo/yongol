//ff:func feature=manifest type=test control=sequence
//ff:what mm03Counts — max_attempts 음수, backup_codes 범위 밖이면 걸린다
package manifest

import "testing"

func TestMm03Counts(t *testing.T) {
	expectFindings(t, mm03Counts(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm03Counts(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      max_attempts: 5\n      backup_codes: 10\n")))
	expectFindings(t, mm03Counts(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      max_attempts: -1\n      backup_codes: 21\n")), "backend.auth.mfa.max_attempts", "backend.auth.mfa.backup_codes")
	expectFindings(t, mm03Counts(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      backup_codes: -2\n")), "backend.auth.mfa.backup_codes")
}
