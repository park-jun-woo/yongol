//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what targetsColumn — UPDATE SET 목록에 열(kebab)이 대상으로 있는가
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// targetsColumn reports whether the SET list of an UPDATE assigns column
// col (kebab-case); an assignment to a field or subscript of the column
// (col.f, col[1]) writes it too.
func targetsColumn(list []*pg.Node, col string) bool {
	for _, n := range list {
		if kebabName(n.GetResTarget().GetName()) == col {
			return true
		}
	}
	return false
}
