//ff:func feature=manifest type=rule control=sequence
//ff:what ma04SecretEnvName — auth.secret_env가 환경 변수 이름 꼴이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma04SecretEnvName finds a secret_env that is not an environment variable name.
func ma04SecretEnvName(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV009, map[string]any{"environment": a.SecretEnv}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.secret_env", Message: "auth.secret_env " + quote(a.SecretEnv) + " is not an environment variable name ([A-Za-z_][A-Za-z0-9_]*)"}}
}
