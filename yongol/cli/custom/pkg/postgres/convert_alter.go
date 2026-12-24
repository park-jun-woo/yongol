//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what convertAlter — ALTER TABLE 문을 추가 조각(ADD COLUMN·ADD CONSTRAINT)으로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertAlter converts an ALTER TABLE statement into a fragment holding
// the columns and constraints it adds. ALTER of other object kinds
// (VIEW, INDEX, ...) and other subcommands are reported.
func convertAlter(f *sourceFile, s *pg.AlterTableStmt, start, end int) fragment {
	t := &schema.Table{Pos: f.pos(start)}
	t.Schema, t.Name = relation(f, s.Relation)
	fr := fragment{delta: t, elems: []element{{start: start, end: end, what: "ALTER TABLE statement"}}}
	if s.Objtype != pg.ObjectType_OBJECT_TABLE {
		f.report(start, schema.CodeUnsupportedStatement, "ALTER "+s.Objtype.String()+" is not supported")
		return fragment{elems: fr.elems}
	}
	for _, n := range s.Cmds {
		if el, ok := convertAlterCmd(f, t, n.GetAlterTableCmd(), start); ok {
			fr.elems = append(fr.elems, el)
		}
	}
	return fr
}
