//ff:func feature=postgres type=test control=sequence
//ff:what addPrimaryKey — 첫 기본키는 정하고, 두 번째는 기존 키를 지키고 그 위치에 PGV-005를 진단한다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddPrimaryKey(t *testing.T) {
	f := testFile(t, "CREATE TABLE t (a int PRIMARY KEY,\n  b int PRIMARY KEY)")
	tb := &schema.Table{Name: "t"}
	addPrimaryKey(f, tb, []string{"a", "b"}, 22)
	if !slices.Equal(tb.PrimaryKey, []string{"a", "b"}) || len(f.diags) != 0 {
		t.Fatalf("first: pk=%v diags=%v", tb.PrimaryKey, f.diags)
	}
	addPrimaryKey(f, tb, []string{"c"}, 43)
	want := diagnostic.Diagnostic{
		Pos:     diagnostic.Pos{File: "t.sql", Line: 2, Col: 9},
		Code:    schema.CodeDuplicatePrimaryKey,
		Message: "table t already has PRIMARY KEY (a, b)",
	}
	if !slices.Equal(tb.PrimaryKey, []string{"a", "b"}) || len(f.diags) != 1 || !diagnostic.Equal(f.diags[0], filledDiag(want)) {
		t.Errorf("second: pk=%v diags=%v", tb.PrimaryKey, f.diags)
	}
}
