//ff:func feature=pgmf type=test control=sequence
//ff:what PGMFV-004 — 역할 클레임 열 CHECK에 없는 루트 역할만, 그 역할 id 위치로. CHECK·역할 클레임이 없으면 판정하지 않는다
package pgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestPgmfv004RoleCheckValues(t *testing.T) {
	in := fixtureInput()
	if got := pgmfv004RoleCheckValues(in); got != nil {
		t.Fatalf("allowed: %+v", got)
	}
	in.Roles[1] = manifest.Role{ID: "staff"}
	got := pgmfv004RoleCheckValues(in)
	if len(got) != 1 || got[0].Pos.Line != 3 || got[0].Message != `role "staff" is not allowed by the CHECK of column role (claim Role) of user_table users, which allows admin, member` {
		t.Fatalf("not allowed: %+v", got)
	}
	delete(in.Auth.Claims, "Role")
	if got := pgmfv004RoleCheckValues(in); got != nil {
		t.Fatalf("no role claim: %+v", got)
	}
	in.Auth.Claims["Roles"] = manifest.Claim{Key: "role", Type: "[]string"}
	in.UserTables[0].Checks = nil
	if got := pgmfv004RoleCheckValues(in); got != nil {
		t.Fatalf("no check: %+v", got)
	}
}
