//ff:func feature=manifest type=rule control=sequence
//ff:what ma03SecretLiteral — auth.secret에 서명 키를 직접 적었다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma03SecretLiteral finds a literal signing key in auth.secret.
func ma03SecretLiteral(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV008, map[string]any{"secretLength": len(a.Secret)}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.secret", Message: "auth.secret must not hold a literal signing key; use secret_env to name an environment variable"}}
}
