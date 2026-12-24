//ff:func feature=manifest type=test control=sequence
//ff:what ma03SecretLiteral — secret이 있으면 걸리고 없거나 auth가 없으면 통과한다
package manifest

import "testing"

func TestMa03SecretLiteral(t *testing.T) {
	expectFindings(t, ma03SecretLiteral(testInput(t, "backend:\n  auth:\n    secret: hunter2\n")), "backend.auth.secret")
	expectFindings(t, ma03SecretLiteral(testInput(t, "backend:\n  auth:\n    secret_env: JWT_SECRET\n")))
	expectFindings(t, ma03SecretLiteral(testInput(t, "kind: Project\n")))
}
