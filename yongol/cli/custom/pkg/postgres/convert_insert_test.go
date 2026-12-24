//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertInsert — INSERT 문을 끝 ;까지 원문 그대로 대상 테이블 조각에 담고 ON CONFLICT DO NOTHING이면 충돌 무시로 표시한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertInsert(t *testing.T) {
	cases := []struct {
		name, sql, schemaName, wantSQL string
		end                            int // statement end; 0 takes it from stmtSpan
		wantIgnore                     bool
	}{
		{"do nothing with semicolon after comment", "-- seed\nINSERT INTO s.t (a) VALUES (1) ON CONFLICT DO NOTHING /* c */ ;\nSELECT 1;", "s",
			"INSERT INTO s.t (a) VALUES (1) ON CONFLICT DO NOTHING /* c */ ;", 0, true},
		{"no semicolon", "-- seed\nINSERT INTO t VALUES (1)", "public", "INSERT INTO t VALUES (1)", 0, false},
		{"do update", "-- seed\nINSERT INTO t VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 2;", "public",
			"INSERT INTO t VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 2;", 0, false},
		// hand-built end: the token at end is not ";", so the text stops at end
		{"end before a non-semicolon token", "-- seed\nINSERT INTO t VALUES (1);", "public", "INSERT INTO t", 21, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			start, end := stmtSpan(f, raw)
			end = map[bool]int{true: end, false: tc.end}[tc.end == 0]
			fr := convertInsert(f, raw.Stmt.GetInsertStmt(), start, end)
			d, pos := fr.delta, diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}
			if fr.create || d.Schema != tc.schemaName || d.Name != "t" || d.Pos != pos || len(d.Inserts) != 1 || d.Inserts[0] != (schema.Insert{SQL: tc.wantSQL, Pos: pos, IgnoreConflicts: tc.wantIgnore}) || len(fr.elems) != 1 || fr.elems[0] != (element{start: start, end: end, kind: elemInsert, table: d, what: "INSERT statement"}) {
				t.Errorf("delta=%+v elems=%+v", *d, fr.elems)
			}
		})
	}
}
