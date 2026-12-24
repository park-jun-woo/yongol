//ff:func feature=postgres type=parser control=sequence
//ff:what convertCreate — CREATE TABLE 문을 새 테이블 조각으로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertCreate converts a CREATE TABLE statement into a fragment that
// defines a new table.
func convertCreate(f *sourceFile, s *pg.CreateStmt, start, end int) fragment {
	t := &schema.Table{Pos: f.pos(start)}
	t.Schema, t.Name = relation(f, s.Relation)
	reportOptions(f, start, "CREATE TABLE", createOptions(s))
	elems := []element{{start: start, end: end, kind: elemTable, table: t, what: "table " + t.Name}}
	elems = append(elems, convertTableElts(f, t, s.TableElts, start)...)
	return fragment{create: true, delta: t, elems: elems}
}
