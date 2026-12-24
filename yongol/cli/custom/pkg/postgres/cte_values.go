//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what cteValues — WITH 멤버 문장마다 열에 써 넣는 값 식을 모은다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// cteValues returns the written value expressions (writtenValues) of
// every member of w; nil gives none.
func cteValues(w *pg.WithClause) []*pg.Node {
	var out []*pg.Node
	for _, c := range w.GetCtes() {
		out = append(out, writtenValues(c.GetCommonTableExpr().GetCtequery())...)
	}
	return out
}
