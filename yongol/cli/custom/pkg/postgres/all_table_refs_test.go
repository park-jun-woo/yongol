//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what allTableRefs — WITH 멤버·DML 대상·하위 질의·FROM·JOIN의 모든 테이블 참조를 원문 위치 순으로
package postgres

import (
	"slices"
	"testing"
)

func TestAllTableRefs(t *testing.T) {
	sql := "WITH w AS (SELECT * FROM a) UPDATE b SET x = (SELECT 1 FROM c) FROM w JOIN d ON true WHERE EXISTS (SELECT 1 FROM e) RETURNING (SELECT 1 FROM f);\nSELECT 1;"
	qf, stmts := testQueryFile(t, sql)
	got := allTableRefs(qf.sourceFile, stmts[0].Stmt)
	var names []string
	var cols []int
	for _, r := range got {
		names = append(names, r.Name)
		cols = append(cols, r.Pos.Col)
	}
	if want := []string{"a", "b", "c", "w", "d", "e", "f"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
	if !slices.IsSorted(cols) {
		t.Errorf("positions not in source order: %v", cols)
	}
	if got := allTableRefs(qf.sourceFile, stmts[1].Stmt); got != nil {
		t.Errorf("no tables: got %+v", got)
	}
}
