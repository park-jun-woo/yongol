//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what mx05TLSEnvName — tls 블록의 값이 환경 변수 이름 꼴이 아니다(경로나 PEM을 직접 적음)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mx05TLSEnvName finds a value of a tls block that is not the name of an
// environment variable, by the rule of auth.secret_env (MFV-009). The
// value is not repeated in the message: it may be a pasted private key.
func mx05TLSEnvName(in *input) []Finding {
	var out []Finding
	for _, l := range listeners(in) {
		if l.TLS == nil {
			continue // MFV-078
		}
		for _, v := range [][2]string{{"cert_env", l.TLS.CertEnv}, {"key_env", l.TLS.KeyEnv}, {"client_ca_env", l.TLS.ClientCAEnv}} {
			if manifestCase(policy.CheckingMFV009, map[string]any{"environment": v[1]}) {
				out = append(out, Finding{Path: l.Path + "." + v[0], Message: l.Path + "." + v[0] + " is not an environment variable name ([A-Za-z_][A-Za-z0-9_]*)"})
			}
		}
	}
	return out
}
