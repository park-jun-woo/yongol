//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertIndex — CREATE INDEX를 대상 테이블 조각의 인덱스 하나(이름·UNIQUE·방식·키·WHERE·위치)로 바꾸고 미지원 절을 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertIndex(t *testing.T) {
	pos := diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}
	cases := []struct {
		name, sql, schemaName string
		want                  schema.Index
		wantDiags             []diagnostic.Diagnostic
	}{
		{"unique partial", "-- lead\nCREATE UNIQUE INDEX ix ON s.t USING hash (a, lower(b) DESC) WHERE a > 0 AND (b IS NULL);", "s",
			schema.Index{Name: "ix", Unique: true, Method: "hash", Where: "a > 0 AND (b IS NULL)", Pos: pos,
				Parts: []schema.IndexPart{{Column: "a", Source: "a"}, {Source: "lower(b) DESC"}}}, nil},
		{"plain with INCLUDE", "\nCREATE INDEX ON t (a) INCLUDE (b)", "public",
			schema.Index{Method: "btree", Pos: pos, Parts: []schema.IndexPart{{Column: "a", Source: "a"}}},
			[]diagnostic.Diagnostic{{Pos: pos, Code: schema.CodeUnsupportedClause, Message: "INCLUDE in CREATE INDEX is not supported"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			start, end := stmtSpan(f, raw)
			fr := convertIndex(f, raw.Stmt.GetIndexStmt(), start, end)
			d, elOK := fr.delta, len(fr.elems) == 1 && fr.elems[0] == element{start: start, end: end, what: "CREATE INDEX statement"}
			if !elOK || fr.create || d.Schema != tc.schemaName || d.Name != "t" || d.Pos != pos || len(d.Indexes) != 1 || !testIndexEqual(d.Indexes[0], tc.want) || !equalDiags(f.diags, filledDiags(tc.wantDiags)) {
				t.Errorf("delta=%+v elems=%+v diags=%v", *d, fr.elems, f.diags)
			}
		})
	}
}
