//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what paramNumbers — 노드가 매개변수면 그 번호, 목록(IN (…))이면 그 안의 매개변수 번호들
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// paramNumbers returns the number of n when n is a parameter, or the
// numbers of the parameter items of n when it is a list (IN ($1, $2)).
func paramNumbers(n *pg.Node) []int {
	if k := paramNumber(n); k > 0 {
		return []int{k}
	}
	var out []int
	for _, item := range n.GetList().GetItems() {
		if k := paramNumber(item); k > 0 {
			out = append(out, k)
		}
	}
	return out
}
