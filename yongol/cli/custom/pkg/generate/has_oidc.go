//ff:func feature=generate type=util control=sequence
//ff:what hasOIDC — manifest가 외부 OIDC 로그인(backend.auth.oidc)을 선언했는지
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// hasOIDC reports whether m declares backend.auth.oidc.
func hasOIDC(m *manifest.Manifest) bool {
	return m.Backend.Auth != nil && m.Backend.Auth.OIDC != nil
}
