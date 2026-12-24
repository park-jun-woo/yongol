//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what reportOptions — 쓰인 절마다 "X in where is not supported" 진단을 offset 위치에 남기고, 안 쓰인 절은 건너뛴다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReportOptions(t *testing.T) {
	f := newSourceFile("t.sql", "-- x\nCREATE TABLE t ();\n")
	opts := []option{{true, "INHERITS"}, {false, "TABLESPACE"}, {true, "ON COMMIT"}}
	reportOptions(f, 5, "CREATE TABLE", opts)
	reportOptions(f, 5, "CREATE TABLE", nil)
	reportOptions(f, 5, "CREATE TABLE", []option{{false, "OF type"}})
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}, Code: schema.CodeUnsupportedClause, Message: "INHERITS in CREATE TABLE is not supported"},
		{Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}, Code: schema.CodeUnsupportedClause, Message: "ON COMMIT in CREATE TABLE is not supported"},
	}
	if len(f.diags) != len(want) {
		t.Fatalf("diags = %v, want %v", f.diags, want)
	}
	for i := range want {
		if !diagnostic.Equal(f.diags[i], filledDiag(want[i])) {
			t.Errorf("diag %d = %+v, want %+v", i, f.diags[i], want[i])
		}
	}
}
