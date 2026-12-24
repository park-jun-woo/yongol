//ff:func feature=pgmf type=test control=sequence
//ff:what PGMFV-002 — user_table에 없는 클레임 열만. user_table이 없으면 판정하지 않는다
package pgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestPgmfv002UnknownClaimColumn(t *testing.T) {
	in := fixtureInput()
	if got := pgmfv002UnknownClaimColumn(in); got != nil {
		t.Fatalf("all columns: %+v", got)
	}
	in.Auth.Claims["Email"] = manifest.Claim{Key: "email", Type: "string"}
	got := pgmfv002UnknownClaimColumn(in)
	if len(got) != 1 || got[0].Message != `claim Email key "email" is no column of user_table users` {
		t.Fatalf("missing column: %+v", got)
	}
	in.UserTables = nil
	if got := pgmfv002UnknownClaimColumn(in); got != nil {
		t.Fatalf("no table: %+v", got)
	}
}
