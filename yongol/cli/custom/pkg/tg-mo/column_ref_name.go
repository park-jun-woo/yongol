//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what columnRefName — 노드가 열 참조(col, t.col)면 한정어와 열 이름
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// columnRefName returns the qualifier and the column of n when n is a
// column reference col or t.col; ok is false for anything else (t.*,
// schema.t.col, an expression).
func columnRefName(n *pg.Node) (qual, col string, ok bool) {
	fields := n.GetColumnRef().GetFields()
	if len(fields) == 0 || len(fields) > 2 {
		return "", "", false
	}
	var names []string
	for _, f := range fields {
		s := f.GetString_()
		if s == nil {
			return "", "", false
		}
		names = append(names, s.Sval)
	}
	if len(names) == 1 {
		return "", names[0], true
	}
	return names[0], names[1], true
}
