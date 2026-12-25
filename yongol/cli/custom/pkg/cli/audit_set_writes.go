//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditSetWrites — UPDATE·ON CONFLICT DO UPDATE의 SET 열 = 값들(열의 필드·첨자에 쓰는 것은 뺀다)
package cli

import pg "github.com/pganalyze/pg_query_go/v6"

// auditSetWrites returns the assignments of list to columns of rel. An
// assignment to a field or subscript (col.f, col[1]) is left out.
func auditSetWrites(rel *pg.RangeVar, list []*pg.Node) []auditWrite {
	var out []auditWrite
	for _, n := range list {
		if rt := n.GetResTarget(); len(rt.GetIndirection()) == 0 {
			out = append(out, auditWrite{Table: rel, Column: rt.GetName(), Value: rt.GetVal()})
		}
	}
	return out
}
