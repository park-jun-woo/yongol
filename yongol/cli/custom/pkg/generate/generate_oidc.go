//ff:func feature=generate type=generator control=sequence
//ff:what generateOIDC — backend.auth.oidc가 있으면 internal/oidc(TANGDOWN 참조 yongol/oidc의 Start·Finish)를 쓴다
package generate

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// generateOIDC writes internal/oidc, the reference yongol/oidc, when the
// manifest declares backend.auth.oidc.
func generateOIDC(backend string, m *manifest.Manifest) error {
	if !hasOIDC(m) {
		return nil
	}
	data := oidcData{OIDC: *m.Backend.Auth.OIDC, SecretEnv: manifest.Resolve(m).SecretEnv}
	return renderTemplate("oidc.go.tmpl", filepath.Join(backend, "internal", "oidc", "oidc.go"), data)
}
