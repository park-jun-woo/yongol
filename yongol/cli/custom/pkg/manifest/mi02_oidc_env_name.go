//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mi02OIDCEnvName — oidc 블록의 *_env 값이 환경 변수 이름 꼴이 아니다(비밀이나 이메일을 직접 적음)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mi02OIDCEnvName finds a value of the oidc block that is not the name of
// an environment variable, by the rule of auth.secret_env (MFV-009). The
// value is not repeated in the message: it may be a pasted secret.
func mi02OIDCEnvName(in *input) []Finding {
	o := miBlock(in)
	if o == nil {
		return nil
	}
	var out []Finding
	for _, v := range miOIDCEnvs(o) {
		if manifestCase(policy.CheckingMFV009, map[string]any{"environment": v[1]}) {
			out = append(out, Finding{Path: "backend.auth.oidc." + v[0], Message: "backend.auth.oidc." + v[0] + " is not an environment variable name ([A-Za-z_][A-Za-z0-9_]*)"})
		}
	}
	return out
}
