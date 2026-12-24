//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what columnWrites — 쿼리 어딘가의 UPDATE(WITH 안 포함)·ON CONFLICT DO UPDATE가 테이블의 열(kebab)을 SET한 횟수와 SQL로 전이 검증한 횟수
package tgmo

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// With transition keys, a proven SQL guard exempts only its own write.
// columnWrites counts writes and guarded writes to column col (kebab-case) of
// table anywhere in its statement, whatever the value: a parameter, a
// literal or an expression (SET status = 'ended' writes the state as much
// as SET status = @status). The statement kind does not matter: an
// UPDATE inside a WITH member of an INSERT or a SELECT counts, as does
// ON CONFLICT DO UPDATE (writesColumn). A query with a $N parameter and
// one that does not parse give zero counts.
func columnWrites(q *schema.Query, table, col string, transitions map[string]bool) (writes, guarded int) {
	if positionalParams(q) > 0 {
		return 0, 0
	}
	sql, _, ok := numberedSQL(q)
	if !ok {
		return 0, 0
	}
	tree, err := pg.Parse(sql)
	if err != nil {
		return 0, 0
	}

	visit := func(n protoreflect.ProtoMessage) {
		if writesColumn(n, table, col) {
			u, _ := n.(*pg.UpdateStmt)
			writes++
			if guardedMove(u, table, col, transitions) {
				guarded++
			}
		}
	}
	for _, st := range tree.GetStmts() {
		walkNodes(st.ProtoReflect(), visit)
	}
	return writes, guarded
}
