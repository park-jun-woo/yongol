//ff:func feature=postgres type=parser control=sequence
//ff:what foreignKey — FOREIGN KEY/REFERENCES 제약을 외래키로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// foreignKey converts a FOREIGN KEY or inline REFERENCES constraint whose
// referencing columns are cols.
func foreignKey(f *sourceFile, c *pg.Constraint, cols []string) schema.ForeignKey {
	fk := schema.ForeignKey{
		Name:       c.Conname,
		Columns:    cols,
		RefColumns: stringList(c.PkAttrs),
		OnDelete:   fkAction(c.FkDelAction),
		OnUpdate:   fkAction(c.FkUpdAction),
		Pos:        f.pos(int(c.Location)),
	}
	fk.RefSchema, fk.RefTable = relation(f, c.Pktable)
	return fk
}
