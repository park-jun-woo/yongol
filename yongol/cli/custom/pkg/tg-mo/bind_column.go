//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.bindColumn — col이 열 참조면 other의 매개변수(목록)를 그 열에 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// bindColumn records the parameters of other (a parameter or a list of
// them) as typed after the column col references, when col is one.
func (s *sqlScan) bindColumn(col, other *pg.Node) {
	qual, name, ok := columnRefName(col)
	if !ok {
		return
	}
	for _, k := range paramNumbers(other) {
		s.Uses = append(s.Uses, paramUse{Number: k, Qual: qual, Column: name})
	}
}
