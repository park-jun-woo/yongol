//ff:func feature=postgres type=test control=sequence
//ff:what uniqueConstraintIndex — UNIQUE 제약을 이름·btree·열 순서·위치를 지닌 고유 인덱스로 나타낸다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUniqueConstraintIndex(t *testing.T) {
	f, raw := testStmt(t, "CREATE TABLE t (a int, b int,\n  CONSTRAINT uq UNIQUE (b, a))")
	c := raw.Stmt.GetCreateStmt().TableElts[2].GetConstraint()
	idx := uniqueConstraintIndex(f, c, stringList(c.Keys))
	wantParts := []schema.IndexPart{{Column: "b", Source: "b"}, {Column: "a", Source: "a"}}
	if idx.Name != "uq" || !idx.Unique || idx.Method != "btree" || idx.Where != "" || !slices.Equal(idx.Parts, wantParts) {
		t.Errorf("index = %+v", idx)
	}
	if idx.Pos != (diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}) {
		t.Errorf("pos = %+v", idx.Pos)
	}
	if empty := uniqueConstraintIndex(f, c, nil); len(empty.Parts) != 0 || empty.Parts == nil {
		t.Errorf("no columns: parts = %#v", empty.Parts)
	}
}
