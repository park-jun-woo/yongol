//ff:func feature=schema type=test control=iteration dimension=1
//ff:what Diagnostic.String — "file:line:col: CODE: message" 형태로 쓴다(위치 없는 진단 포함)
package schema

import "testing"

func TestDiagnosticString(t *testing.T) {
	cases := []struct {
		d    Diagnostic
		want string
	}{
		{Diagnostic{Pos: Pos{File: "db/users.sql", Line: 12, Col: 5}, Code: CodeUnknownColumn, Message: `column "x" not found`},
			`db/users.sql:12:5: PGV-002: column "x" not found`},
		{Diagnostic{Pos: Pos{File: "db"}, Code: CodeRead, Message: "open db: no such file or directory"},
			"db:0:0: PGP-001: open db: no such file or directory"},
		{Diagnostic{}, ":0:0: : "},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}
