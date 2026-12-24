//ff:func feature=postgres type=parser control=sequence
//ff:what convertInsert — 최상위 INSERT 문을 원문 그대로 테이블 조각에 담는다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertInsert converts a top-level INSERT into a fragment holding the
// statement verbatim, including its terminating ";" when present.
func convertInsert(f *sourceFile, s *pg.InsertStmt, start, end int) fragment {
	t := &schema.Table{Pos: f.pos(start)}
	t.Schema, t.Name = relation(f, s.Relation)
	sqlEnd := end
	if k := f.tokenAt(end); k < len(f.tokens) && f.tokens[k].Token == pg.Token_ASCII_59 {
		sqlEnd = int(f.tokens[k].End)
	}
	t.Inserts = []schema.Insert{{
		SQL:             f.text[start:sqlEnd],
		Pos:             f.pos(start),
		IgnoreConflicts: s.OnConflictClause.GetAction() == pg.OnConflictAction_ONCONFLICT_NOTHING,
	}}
	return fragment{delta: t, elems: []element{{start: start, end: end, kind: elemInsert, table: t, what: "INSERT statement"}}}
}
