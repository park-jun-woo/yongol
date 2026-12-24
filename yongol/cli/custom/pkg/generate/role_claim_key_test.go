//ff:func feature=generate type=test control=iteration dimension=1
//ff:what roleClaimKey 시험 — 클레임 필드 이름을 JWT 키로 바꾸고, 비었거나 선언되지 않았거나 auth가 없으면 그대로 둔다
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestRoleClaimKey(t *testing.T) {
	withAuth := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{Claims: map[string]manifest.Claim{
		"ID":   {Key: "id", Type: "int64"},
		"Role": {Key: "role", Type: "string"},
	}}}}
	noAuth := &manifest.Manifest{}
	for _, c := range []struct {
		m     *manifest.Manifest
		field string
		want  string
	}{
		{withAuth, "Role", "role"},
		{withAuth, "", ""},
		{withAuth, "Roles", "Roles"},
		{noAuth, "Role", "Role"},
	} {
		if got := roleClaimKey(c.m, c.field); got != c.want {
			t.Errorf("roleClaimKey(%q) = %q, want %q", c.field, got, c.want)
		}
	}
}
