//ff:func feature=generate type=test control=iteration dimension=1
//ff:what mfaRoleClaims — role_claim을 적으면 그것 하나, 아니면 선언한 Role·Roles를 모두 본다
package generate

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestMFARoleClaims(t *testing.T) {
	role, roles := manifest.Claim{Key: "role"}, manifest.Claim{Key: "userRoles"}
	for _, tc := range []struct {
		explicit string
		claims   map[string]manifest.Claim
		want     []claimData
	}{
		{"", map[string]manifest.Claim{"Role": role, "Roles": roles, "ID": {Key: "id"}}, []claimData{{"role", "role"}, {"userRoles", "user-roles"}}},
		{"", map[string]manifest.Claim{"Role": role, "Roles": role}, []claimData{{"role", "role"}}},
		{"", map[string]manifest.Claim{"Roles": roles}, []claimData{{"userRoles", "user-roles"}}},
		{"", map[string]manifest.Claim{"ID": {Key: "id"}}, nil},
		{"rank", map[string]manifest.Claim{"Role": role, "Roles": roles}, []claimData{{"rank", "rank"}}},
	} {
		if got := mfaRoleClaims(&manifest.Auth{Claims: tc.claims, MFA: &manifest.MFA{RoleClaim: tc.explicit}}); !slices.Equal(got, tc.want) {
			t.Errorf("%q %v: %v", tc.explicit, tc.claims, got)
		}
	}
}
