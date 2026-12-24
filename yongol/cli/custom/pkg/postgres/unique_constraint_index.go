//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what uniqueConstraintIndex — UNIQUE 제약을 btree 고유 인덱스로 나타낸다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// uniqueConstraintIndex represents a UNIQUE constraint on cols as the
// unique btree index PostgreSQL builds for it.
func uniqueConstraintIndex(f *sourceFile, c *pg.Constraint, cols []string) schema.Index {
	parts := make([]schema.IndexPart, 0, len(cols))
	for _, col := range cols {
		parts = append(parts, schema.IndexPart{Column: col, Source: col})
	}
	return schema.Index{Name: c.Conname, Unique: true, Method: "btree", Parts: parts, Pos: f.pos(int(c.Location))}
}
