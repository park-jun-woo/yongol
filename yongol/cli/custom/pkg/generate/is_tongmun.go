//ff:func feature=generate type=util control=sequence
//ff:what isTongmun — manifest가 통문의 헤더 인증(backend.auth.type: tongmun)을 선언했는지
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// isTongmun reports whether m declares backend.auth.type: tongmun. Such a
// server has no JWT, no auth cookie and no CSRF token.
func isTongmun(m *manifest.Manifest) bool {
	return m.Backend.Auth != nil && m.Backend.Auth.Type == "tongmun"
}
