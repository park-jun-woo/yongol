//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what stateParams — UPDATE 쿼리가 SET 테이블.상태 열 = @x로 상태 열에 쓰는 매개변수 이름들(UPDATE 아님·$N·파싱 실패는 없음)
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// stateParams returns the named parameters an UPDATE query q assigns to
// column col (kebab-case) of table: SET col = @x of UPDATE table, or of
// its ON CONFLICT clause. Other statements, a $N parameter or a query
// that does not parse give nil.
func stateParams(q *schema.Query, table, col string) []string {
	if q.Stmt.Kind != schema.StmtUpdate || positionalParams(q) > 0 {
		return nil
	}
	s, names, ok := scanQuery(q)
	if !ok {
		return nil
	}
	var out []string
	for _, u := range s.Uses {
		if u.Table != "" && strings.EqualFold(u.Table, table) && kebabName(u.Column) == col {
			out = append(out, names[u.Number-1])
		}
	}
	return out
}
