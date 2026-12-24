//ff:func feature=pgmf type=test control=sequence
//ff:what PGMFV-001 — user_table 정의가 없을 때만, user_table 키 위치로. 비었으면 아님(MFV-011)
package pgmf

import "testing"

func TestPgmfv001UnknownUserTable(t *testing.T) {
	in := fixtureInput()
	if got := pgmfv001UnknownUserTable(in); got != nil {
		t.Fatalf("defined: %+v", got)
	}
	in.Auth.UserTable, in.UserTables = "user", nil
	got := pgmfv001UnknownUserTable(in)
	if len(got) != 1 || got[0].Pos.Line != 2 || got[0].Message != `backend.auth.user_table "user" is no table of any database` {
		t.Fatalf("missing: %+v", got)
	}
	in.Auth.UserTable = ""
	if got := pgmfv001UnknownUserTable(in); got != nil {
		t.Fatalf("empty: %+v", got)
	}
}
