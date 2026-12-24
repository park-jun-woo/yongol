//ff:func feature=manifest type=test control=sequence
//ff:what ma04SecretEnvName — 올바른 이름·빈 값·auth 없음은 통과, 잘못된 이름은 걸린다
package manifest

import "testing"

func TestMa04SecretEnvName(t *testing.T) {
	expectFindings(t, ma04SecretEnvName(testInput(t, "backend:\n  auth:\n    secret_env: JWT_SECRET\n")))
	expectFindings(t, ma04SecretEnvName(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma04SecretEnvName(testInput(t, "kind: Project\n")))
	expectFindings(t, ma04SecretEnvName(testInput(t, "backend:\n  auth:\n    secret_env: \"jwt-secret\"\n")), "backend.auth.secret_env")
}
