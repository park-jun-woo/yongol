//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what scanQuery — 쿼리를 $k로 바꿔 pg_query로 파싱하고 트리를 훑는다(매개변수 이름 목록과 함께, 못 하면 거짓)
package tgmo

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// scanQuery parses q with its named parameters numbered (numberedSQL)
// and walks the tree once; names[k-1] is the name of $k. ok is false when
// the rewrite or the parse fails.
func scanQuery(q *schema.Query) (s *sqlScan, names []string, ok bool) {
	sql, names, ok := numberedSQL(q)
	if !ok {
		return nil, nil, false
	}
	tree, err := pg.Parse(sql)
	if err != nil {
		return nil, nil, false
	}
	s = &sqlScan{Refs: map[int]int{}}
	for _, st := range tree.GetStmts() {
		walkNodes(st.ProtoReflect(), s.visit)
	}
	return s, names, true
}
