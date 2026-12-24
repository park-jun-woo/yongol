//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.bindRow — INSERT 값 줄의 i번째 매개변수를 i번째 열에 묶는다(열 수와 값 수가 다르면 안 묶음)
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// bindRow records the i-th value of an INSERT row, when it is a
// parameter, as typed after the i-th column cols names in rel. A row
// whose length differs from cols is left unbound.
func (s *sqlScan) bindRow(rel *pg.RangeVar, cols []string, vals []*pg.Node) {
	if len(vals) != len(cols) {
		return
	}
	for i, v := range vals {
		if k := paramNumber(v); k > 0 {
			s.Uses = append(s.Uses, paramUse{Number: k, Schema: rel.GetSchemaname(), Table: rel.GetRelname(), Column: cols[i]})
		}
	}
}
