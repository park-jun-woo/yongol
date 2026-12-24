//ff:func feature=generate type=util control=sequence
//ff:what roleClaimKey — frontend.auth.role_field(클레임 필드 이름)를 JWT 본문 키로 바꾼다
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// roleClaimKey turns frontend.auth.role_field, a backend.auth.claims field
// name (MFV-020), into the JWT payload key the generated runtime reads
// (claims "Role: role:string" → "role"). A field the claims do not declare is
// passed through as written; yongl check reported it before.
func roleClaimKey(m *manifest.Manifest, field string) string {
	if field == "" || m.Backend.Auth == nil {
		return field
	}
	if c, ok := m.Backend.Auth.Claims[field]; ok && c.Key != "" {
		return c.Key
	}
	return field
}
