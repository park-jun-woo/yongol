//ff:func feature=pgmf type=test control=sequence
//ff:what PGMFV-003 — 열 타입에 맞지 않는 클레임 타입만. 열이 없거나 클레임 타입이 아니면 판정하지 않는다
package pgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestPgmfv003ClaimColumnType(t *testing.T) {
	in := fixtureInput()
	if got := pgmfv003ClaimColumnType(in); got != nil {
		t.Fatalf("fits: %+v", got)
	}
	in.Auth.Claims["ID"] = manifest.Claim{Key: "id", Type: "uuid"}
	in.Auth.Claims["Email"] = manifest.Claim{Key: "email", Type: "string"}
	in.Auth.Claims["Role"] = manifest.Claim{Key: "role", Type: "text"}
	got := pgmfv003ClaimColumnType(in)
	if len(got) != 1 || got[0].Message != "claim ID is id:uuid but column id of user_table users is int8" || got[0].Advice != "Declare the claim with the type of the column (int64), or change the column type" {
		t.Fatalf("mismatch: %+v", got)
	}
}
