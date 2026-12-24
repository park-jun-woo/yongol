//ff:func feature=postgres type=parser control=sequence
//ff:what convertIndex — CREATE [UNIQUE] INDEX 문을 인덱스 조각으로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertIndex converts a CREATE INDEX statement into a fragment that
// adds one index to its table.
func convertIndex(f *sourceFile, s *pg.IndexStmt, start, end int) fragment {
	t := &schema.Table{Pos: f.pos(start)}
	t.Schema, t.Name = relation(f, s.Relation)
	reportOptions(f, start, "CREATE INDEX", indexOptions(s))
	parts, closeIdx := indexParts(f, s)
	idx := schema.Index{Name: s.Idxname, Unique: s.Unique, Method: s.AccessMethod, Parts: parts, Pos: f.pos(start)}
	if s.WhereClause != nil {
		idx.Where = indexWhere(f, closeIdx, end)
	}
	t.Indexes = []schema.Index{idx}
	return fragment{delta: t, elems: []element{{start: start, end: end, what: "CREATE INDEX statement"}}}
}
