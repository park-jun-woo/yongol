//ff:func feature=tgmo type=util control=sequence
//ff:what paramNumber — 노드가 매개변수 $k 그 자체면 k, 아니면 0
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// paramNumber returns k when n is the parameter $k itself, else 0.
func paramNumber(n *pg.Node) int {
	return int(n.GetParamRef().GetNumber())
}
