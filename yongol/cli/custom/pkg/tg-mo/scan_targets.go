//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.scanTargets — UPDATE SET·ON CONFLICT DO UPDATE SET의 col = 매개변수를 대상 테이블 열에 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanTargets records SET col = $k of an UPDATE (or ON CONFLICT DO
// UPDATE) of relation rel as typed after rel's column col. Assignments
// to a field or subscript (col.f, col[1]) are left unbound.
func (s *sqlScan) scanTargets(rel *pg.RangeVar, list []*pg.Node) {
	for _, n := range list {
		rt := n.GetResTarget()
		k := paramNumber(rt.GetVal())
		if k == 0 || len(rt.GetIndirection()) > 0 {
			continue
		}
		s.Uses = append(s.Uses, paramUse{Number: k, Schema: rel.GetSchemaname(), Table: rel.GetRelname(), Column: rt.GetName()})
	}
}
