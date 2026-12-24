//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what constTexts — 상수 노드 목록의 값 문자열들(상수가 아닌 것이 섞이면 실패)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// constTexts returns the values of a non-empty list of string or numeric
// constants. It fails when the list is empty or holds anything else.
func constTexts(items []*pg.Node) ([]string, bool) {
	if len(items) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, n := range items {
		v, ok := constText(n.GetAConst())
		if !ok {
			return nil, false
		}
		out = append(out, v)
	}
	return out, true
}
