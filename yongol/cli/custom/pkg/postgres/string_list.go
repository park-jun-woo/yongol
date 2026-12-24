//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what stringList — String 노드 목록(열 이름, 타입 이름 등)을 문자열 목록으로
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// stringList returns the values of a list of String nodes (column lists,
// qualified names). Nodes of other kinds yield "".
func stringList(nodes []*pg.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.GetString_().GetSval())
	}
	return out
}
